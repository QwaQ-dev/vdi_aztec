package node

import (
	"context"
	"time"
)

// Run is the scheduler: at every slot boundary, for every feed this node leads in that
// slot, run a round. It returns when ctx is cancelled.
func (n *Node) Run(ctx context.Context) {
	tickSec := int64(n.tick / time.Second)
	for {
		now := n.now()
		round := uint64(now.Unix() / tickSec)
		n.launch(ctx, round)

		next := time.Unix(int64(round+1)*tickSec, 0).Add(200 * time.Millisecond) // let every clock cross the boundary
		select {
		case <-ctx.Done():
			return
		case <-time.After(next.Sub(now)):
		}
	}
}

func (n *Node) launch(ctx context.Context, round uint64) {
	for _, fs := range n.order {
		if fs.pol.Leader(n.set, round) != n.id {
			continue
		}
		go func(feed string) {
			rctx, cancel := context.WithTimeout(ctx, n.tick)
			defer cancel()
			if _, err := n.RunRound(rctx, feed, round); err != nil {
				n.log.Warn("round failed", "feed", feed, "round", round, "err", err)
			}
		}(fs.pol.Feed)
	}
}
