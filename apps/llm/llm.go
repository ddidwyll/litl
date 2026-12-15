package llm

import (
	"github.com/ddidwyll/litl/contracts"

	"ergo.services/ergo/app"
	"ergo.services/ergo/gen"
)

type Llm struct {
	app.Application
}

type genReq = contracts.GenerationRequest
type genResult = contracts.GenerationResult

const producer = contracts.ProducerLlm

func (a *Llm) Tune(spec gen.ApplicationSpec, _ ...any) (gen.ApplicationSpec, error) {
	return spec, nil
}

func (a *Llm) Init(_ gen.Ref, _ gen.ApplicationMode) error {
	return nil
}

func (a *Llm) Start(_ gen.Ref, _ gen.ApplicationMode) {}
func (a *Llm) Stop(_ gen.Ref, _ error)                {}
func (a *Llm) Terminate(_ error)                      {}
