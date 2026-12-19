package worker

import (
	"context"
	"time"
)

type Poller struct {
	pollRate time.Duration
}

func NewPoller(rate time.Duration) *Poller {
	return &Poller{
		pollRate: rate,
	}
}

func (p *Poller) StartPoller(ctx context.Context) {
	// TODO: (phase 3) rewrite
}
