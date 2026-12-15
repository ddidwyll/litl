package config

import (
	"fmt"

	"github.com/ddidwyll/litl/contracts"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
)

type ConfigProducer struct {
	act.Actor
	contracts.ProducerState
}

func (p *ConfigProducer) Init(_ ...any) error {
	if err := p.RegisterProducer(p, contracts.EventPrepared); err != nil {
		return err
	}
	p.Log().Info("[ConfigProducer] started")
	return nil
}

func (p *ConfigProducer) HandleMessage(_ gen.PID, message any) error {
	req, ok := message.(genReq)
	if !ok {
		return fmt.Errorf("[ConfigProducer] unexpected message: %v", message)
	}
	req.Stage = "prepared"
	req.Performed = true
	return contracts.SendToController(p, req)
}
