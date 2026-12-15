package config

import (
	"github.com/ddidwyll/litl/contracts"

	"ergo.services/ergo/app"
	"ergo.services/ergo/gen"
)

type Config struct {
	app.Application
}

type genReq = contracts.GenerationRequest
type reqInput = contracts.RequestInput
type modelCfg = contracts.ModelConfig

const producer = contracts.ProducerConfig

func (a *Config) Tune(spec gen.ApplicationSpec, _ ...any) (gen.ApplicationSpec, error) {
	return spec, nil
}

func (a *Config) Init(_ gen.Ref, _ gen.ApplicationMode) error {
	return nil
}

func (a *Config) Start(_ gen.Ref, _ gen.ApplicationMode) {}
func (a *Config) Stop(ref gen.Ref, reason error)         {}
func (a *Config) Terminate(reason error)                 {}
