package web

import "ergo.services/ergo/act"

type WebPool struct{ act.Pool }

func (p *WebPool) Init(_ ...any) (opts act.PoolOptions, err error) {
	opts.PoolSize = 3
	opts.WorkerMailboxSize = 10
	opts.WorkerFactory = factory_WebPoolWorker
	return opts, nil
}
