package app

import (
	"fmt"
	"slices"

	"github.com/ddidwyll/litl/contracts"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
)

type Router struct {
	act.Actor
}

var events = []gen.Atom{
	contracts.EventReceived,
	contracts.EventPrepared,
	contracts.EventProcessed,
}

func (r *Router) Init(_ ...any) error {
	for _, name := range events {
		event := gen.Event{Name: name}
		if _, err := r.MonitorEvent(event); err != nil {
			return err
		}
	}

	r.Log().Info("[Router] started")
	return nil
}

func (r *Router) HandleEvent(e gen.MessageEvent) error {
	if !slices.Contains(events, e.Event.Name) {
		return fmt.Errorf("[Router] unexpected event: %#v", e)
	}
	if err := r.Send(gen.Atom("controller"), e.Message); err != nil {
		return err
	}
	return nil
}
