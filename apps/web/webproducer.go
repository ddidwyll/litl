package web

import (
	"fmt"

	"github.com/ddidwyll/litl/contracts"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
)

type WebProducer struct {
	act.Actor
	contracts.ProducerState
}

func (p *WebProducer) Init(_ ...any) error {
	if err := p.RegisterProducer(p, contracts.EventReceived); err != nil {
		return err
	}
	p.Log().Info("[WebProducer] started")
	return nil
}

func (p *WebProducer) HandleMessage(from gen.PID, message any) error {
	req, ok := message.(genReq)
	if !ok {
		return fmt.Errorf("[WebProducer] unexpected message: %v", message)
	}
	req.Stage = "received"
	req.Performed = true
	return contracts.SendToController(p, req)
}
