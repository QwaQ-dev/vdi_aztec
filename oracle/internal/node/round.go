package node

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
	"github.com/QwaQ-dev/vdi_aztec/internal/store"
)

type reportRes struct {
	peer quorum.Operator
	rep  quorum.Report
	err  error
}

type voteRes struct {
	peer quorum.Operator
	sig  quorum.Signature
	err  error
}

// RunRound drives one round of one feed as its leader:
//
//	collect signed reports -> derive the payload -> collect signatures until threshold ->
//	store and broadcast the certificate.
//
// A round that fails is simply lost: the next slot has another leader. There is no
// view change; safety comes from every operator signing one payload per round.
func (n *Node) RunRound(ctx context.Context, feed string, round uint64) (*quorum.Certificate, error) {
	fs, ok := n.feedByName(feed)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownFeed, feed)
	}
	if want := fs.pol.Leader(n.set, round); want != n.id {
		return nil, fmt.Errorf("%w: leader is %d", ErrNotLeader, want)
	}
	if c, err := n.st.Certificate(n.set.ID, fs.id, round); err == nil {
		return c, nil // already done (e.g. restart in the same slot)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}

	own, err := n.ownReport(ctx, fs, round)
	if err != nil {
		return nil, err
	}
	reports, err := n.collectReportsWithRetry(ctx, fs, round, *own)
	if err != nil {
		return nil, err
	}
	sort.Slice(reports, func(i, j int) bool { return reports[i].Operator < reports[j].Operator })

	// IssuedAt is read AFTER the reports are in, and never earlier than any observation.
	issued := uint64(n.now().Unix())
	for _, r := range reports {
		if r.ObservedAt > issued {
			issued = r.ObservedAt
		}
	}
	if fs.pol.RoundAt(issued) != round {
		return nil, fmt.Errorf("%w: round %d, issued_at %d", ErrSlotElapsed, round, issued)
	}
	p := &quorum.Proposal{
		SetID: n.set.ID, Feed: fs.id, Round: round, IssuedAt: issued, Leader: n.id, Reports: reports,
	}
	att, err := quorum.Derive(n.set, fs.pol, p, n.now())
	if err != nil {
		return nil, err
	}
	col, err := quorum.NewCollector(n.set, att)
	if err != nil {
		return nil, err
	}

	// The leader votes like everyone else, behind its own guard.
	mine, err := n.voter.Handle(fs.pol, own, p, n.now())
	if err != nil {
		return nil, fmt.Errorf("node: leader vote: %w", err)
	}
	if err := col.Add(*mine); err != nil {
		return nil, err
	}

	var targets []quorum.Operator
	for _, r := range reports {
		if r.Operator == n.id {
			continue
		}
		if op, ok := n.set.Get(r.Operator); ok {
			targets = append(targets, op)
		}
	}
	n.collectVotes(ctx, p, col, targets)
	// Transient failures: ask again, with the SAME proposal. A follower that already signed
	// it just returns the same signature; one that never saw it signs it now. Never a new
	// payload for this round - that is what the guard exists to refuse.
	for attempt := 0; attempt < n.retries && !col.Reached(); attempt++ {
		if !n.sleepInSlot(ctx, fs, round) {
			break
		}
		var missing []quorum.Operator
		for _, t := range targets {
			if !col.Has(t.ID) {
				missing = append(missing, t)
			}
		}
		n.collectVotes(ctx, p, col, missing)
	}

	cert, err := col.Certificate()
	if err != nil {
		return nil, fmt.Errorf("node: round %d of %s: %w", round, feed, err)
	}
	if err := n.st.SaveCertificate(cert); err != nil {
		return nil, err
	}
	go n.broadcastCertificate(cert)
	n.log.Info("certificate", "feed", feed, "round", round, "signers", len(cert.Signatures), "value", cert.Attestation.Value.String())
	return cert, nil
}

// collectReportsWithRetry re-asks peers while the slot lasts. Nothing has been proposed
// yet at this stage, and every operator answers with its single stored report per round,
// so asking again cannot create inconsistent state.
func (n *Node) collectReportsWithRetry(ctx context.Context, fs *feedState, round uint64, own quorum.Report) ([]quorum.Report, error) {
	for attempt := 0; ; attempt++ {
		reports, err := n.collectReports(ctx, fs, round, own)
		if err == nil {
			return reports, nil
		}
		if attempt >= n.retries || !n.sleepInSlot(ctx, fs, round) {
			return nil, err
		}
	}
}

// sleepInSlot waits RetryDelay and reports whether the round's slot is still current.
func (n *Node) sleepInSlot(ctx context.Context, fs *feedState, round uint64) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(n.retryDelay):
	}
	return fs.pol.RoundAt(uint64(n.now().Unix())) == round
}

func (n *Node) collectReports(ctx context.Context, fs *feedState, round uint64, own quorum.Report) ([]quorum.Report, error) {
	reports := []quorum.Report{own}
	need := n.need(fs)

	rctx, cancel := context.WithTimeout(ctx, n.observeTimeout)
	defer cancel()
	ch := make(chan reportRes, len(n.peers))
	for _, peer := range n.peers {
		go func(peer quorum.Operator) {
			var w wireReport
			err := n.call(rctx, peer, "/p2p/observe", "observe", observeReq{Feed: hex32(fs.id), Round: round}, &w)
			var rep quorum.Report
			if err == nil {
				rep, err = w.toReport()
			}
			ch <- reportRes{peer: peer, rep: rep, err: err}
		}(peer)
	}

	var grace <-chan time.Time
	pending := len(n.peers)
collect:
	for pending > 0 {
		select {
		case res := <-ch:
			pending--
			if res.err != nil {
				n.log.Debug("no report", "peer", res.peer.ID, "err", res.err)
				continue
			}
			r := res.rep
			switch {
			case r.Operator != res.peer.ID || r.SetID != n.set.ID || r.Feed != fs.id || r.Round != round || r.Decimals != fs.pol.Decimals:
				n.log.Warn("report does not match the request", "peer", res.peer.ID)
				continue
			case r.Verify(n.set) != nil:
				n.log.Warn("report signature does not verify", "peer", res.peer.ID)
				continue
			}
			if err := n.st.SaveReport(&r, false); err != nil {
				n.log.Warn("report refused by the store", "peer", res.peer.ID, "err", err)
				continue
			}
			reports = append(reports, r)
			if len(reports) >= need && grace == nil {
				grace = time.After(n.grace)
			}
		case <-grace:
			break collect
		case <-rctx.Done():
			break collect
		}
	}
	if len(reports) < need {
		return nil, fmt.Errorf("%w: %d of %d needed", quorum.ErrNotEnoughReports, len(reports), need)
	}
	return reports, nil
}

func (n *Node) collectVotes(ctx context.Context, p *quorum.Proposal, col *quorum.Collector, targets []quorum.Operator) {
	vctx, cancel := context.WithTimeout(ctx, n.voteTimeout)
	defer cancel()
	ch := make(chan voteRes, len(targets))
	wp := toWireProposal(p)
	for _, peer := range targets {
		go func(peer quorum.Operator) {
			var w wireSig
			err := n.call(vctx, peer, "/p2p/propose", "propose", wp, &w)
			var sig quorum.Signature
			if err == nil {
				sig, err = w.toSig()
			}
			ch <- voteRes{peer: peer, sig: sig, err: err}
		}(peer)
	}
	for i := 0; i < len(targets) && !col.Reached(); i++ {
		select {
		case res := <-ch:
			if res.err != nil {
				n.log.Debug("no vote", "peer", res.peer.ID, "err", res.err)
				continue
			}
			if res.sig.Operator != res.peer.ID {
				n.log.Warn("signature from the wrong operator", "peer", res.peer.ID)
				continue
			}
			if err := col.Add(res.sig); err != nil {
				n.log.Warn("bad signature", "peer", res.peer.ID, "err", err)
			}
		case <-vctx.Done():
			return
		}
	}
}

// broadcastCertificate is best effort: every node can serve the result, but nothing
// depends on the broadcast succeeding.
func (n *Node) broadcastCertificate(c *quorum.Certificate) {
	ctx, cancel := context.WithTimeout(context.Background(), n.voteTimeout)
	defer cancel()
	wc := toWireCert(c)
	for _, peer := range n.peers {
		go func(peer quorum.Operator) {
			if err := n.call(ctx, peer, "/p2p/certificate", "certificate", wc, nil); err != nil {
				n.log.Debug("certificate not delivered", "peer", peer.ID, "err", err)
			}
		}(peer)
	}
	<-ctx.Done()
}
