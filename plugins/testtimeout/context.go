package testtimeout

import (
	"context"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

func applyContextDeadline(cfg *axiom.Config, deadline time.Time) func() {
	cfg.Context.Normalize()

	var cancelRaw, cancelDB, cancelMQ, cancelRPC context.CancelFunc
	cfg.Context.Raw, cancelRaw = context.WithDeadline(cfg.Context.Raw, deadline)
	cfg.Context.DB, cancelDB = context.WithDeadline(cfg.Context.DB, deadline)
	cfg.Context.MQ, cancelMQ = context.WithDeadline(cfg.Context.MQ, deadline)
	cfg.Context.RPC, cancelRPC = context.WithDeadline(cfg.Context.RPC, deadline)

	return func() {
		cancelRaw()
		cancelDB()
		cancelMQ()
		cancelRPC()
	}
}
