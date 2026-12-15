package contracts

import (
	"ergo.services/ergo/gen"
	"fmt"
)

type ProducerState struct {
	eventName  gen.Atom
	eventToken gen.Ref
	registered bool
}

func (ps *ProducerState) RegisterProducer(p gen.Process, eventName gen.Atom) error {
	if token, err := p.RegisterEvent(eventName, gen.EventOptions{}); err != nil {
		return err
	} else {
		ps.eventName = eventName
		ps.eventToken = token
		ps.registered = true
		return nil
	}
}

func (ps *ProducerState) InspectProducer() (gen.Atom, gen.Ref, error) {
	if ps.registered {
		return ps.eventName, ps.eventToken, nil
	} else {
		return "", gen.Ref{}, fmt.Errorf("Producer not registered")
	}
}

type Producer interface {
	InspectProducer() (gen.Atom, gen.Ref, error)
	SendEvent(gen.Atom, gen.Ref, any) error
}

func SendToController(p Producer, event any) error {
	name, token, err := p.InspectProducer()
	if err != nil {
		return err
	}

	return p.SendEvent(name, token, event)
}
