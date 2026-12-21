package node

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QwaQ-dev/vdi_aztec/internal/quorum"
)

// PeerError is a non-2xx answer from another operator.
type PeerError struct {
	Peer   uint8
	Status int
	Code   string
	Msg    string
}

func (e *PeerError) Error() string {
	return fmt.Sprintf("peer %d: %d %s: %s", e.Peer, e.Status, e.Code, e.Msg)
}

// call POSTs a signed message to a peer and decodes the JSON answer into out.
func (n *Node) call(ctx context.Context, peer quorum.Operator, path, typ string, body, out any) error {
	payload, err := n.seal(typ, body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(peer.URL, "/")+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := n.hc.Do(req)
	if err != nil {
		return fmt.Errorf("peer %d: %w", peer.ID, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return fmt.Errorf("peer %d: %w", peer.ID, err)
	}
	if resp.StatusCode/100 != 2 {
		pe := &PeerError{Peer: peer.ID, Status: resp.StatusCode}
		var ae apiError
		if json.Unmarshal(data, &ae) == nil {
			pe.Code, pe.Msg = ae.Code, ae.Msg
		}
		return pe
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}
