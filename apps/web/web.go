package web

import (
	"net/http"

	"github.com/ddidwyll/litl/contracts"

	"ergo.services/ergo/app"
	"ergo.services/ergo/gen"
)

type Web struct {
	app.Application
}

type httpReq = http.Request
type respWriter = http.ResponseWriter

type genReq = contracts.GenerationRequest
type reqInput = contracts.RequestInput

const producer = contracts.ProducerWeb

func (a *Web) Tune(spec gen.ApplicationSpec, _ ...any) (gen.ApplicationSpec, error) {
	return spec, nil
}

func (a *Web) Init(_ gen.Ref, _ gen.ApplicationMode) error {
	return nil
}

func (a *Web) Start(_ gen.Ref, _ gen.ApplicationMode) {}
func (a *Web) Stop(_ gen.Ref, _ error)                {}
func (a *Web) Terminate(_ error)                      {}
