package llm

import (
	"fmt"

	"github.com/ddidwyll/litl/contracts"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
)

type LlmProducer struct {
	act.Actor
	contracts.ProducerState
}

func (p *LlmProducer) Init(_ ...any) error {
	if err := p.RegisterProducer(p, contracts.EventProcessed); err != nil {
		return err
	}
	p.Log().Info("[LlmProducer] started")
	return nil
}

func (p *LlmProducer) HandleMessage(_ gen.PID, message any) error {
	req, ok := message.(genReq)
	if !ok {
		return fmt.Errorf("[LlmProducer] unexpected message: %v", message)
	}
	req.Stage = "processed"
	req.Performed = true
	return contracts.SendToController(p, req)
}
