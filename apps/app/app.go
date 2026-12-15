package app

import (
	"github.com/ddidwyll/litl/contracts"

	"ergo.services/ergo/app"
	"ergo.services/ergo/gen"
)

type App struct {
	app.Application
}

type genReq = contracts.GenerationRequest

func (a *App) Tune(spec gen.ApplicationSpec, _ ...any) (gen.ApplicationSpec, error) {
	return spec, nil
}

func (a *App) Init(_ gen.Ref, _ gen.ApplicationMode) error {
	return nil
}

func (a *App) Start(_ gen.Ref, _ gen.ApplicationMode) {}
func (a *App) Stop(_ gen.Ref, _ error)                {}
func (a *App) Terminate(_ error)                      {}
