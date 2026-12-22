package explorer

import "github.com/QwaQ-dev/vdi_aztec/internal/attest"

func attestFeedBytes(name string) []byte {
	id := attest.FeedID(name)
	return id[:]
}
