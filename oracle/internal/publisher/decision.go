package publisher

import (
	"time"

	"github.com/QwaQ-dev/vdi_aztec/internal/config"
	"github.com/QwaQ-dev/vdi_aztec/internal/mathx"
)

type Reason string

const (
	ReasonFirst     Reason = "first"
	ReasonDeviation Reason = "deviation"
	ReasonHeartbeat Reason = "heartbeat"
)

type Publication struct {
	Price float64
	At    time.Time
}

func ShouldPublish(f config.Feed, newPrice float64, last *Publication, now time.Time, tick time.Duration) (Reason, bool) {
	if last == nil {
		return ReasonFirst, true
	}
	if mathx.PctDiff(newPrice, last.Price) >= f.DeviationPct {
		return ReasonDeviation, true
	}
	if now.Sub(last.At) >= f.Heartbeat-tick {
		return ReasonHeartbeat, true
	}
	return "", false
}
