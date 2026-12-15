package app

import (
	"fmt"

	"github.com/ddidwyll/litl/contracts"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
)

type Controller struct {
	act.Actor
}

func (c *Controller) Init(args ...any) error {
	c.Log().Info("[Controller] started")
	return nil
}

func (c *Controller) HandleMessage(from gen.PID, message any) error {
	req, ok := message.(genReq)
	if !ok || !req.Performed {
		return fmt.Errorf("[Controller] unexpected request: %v", message)
	}

	switch req.Stage {
	case "received":
		target := contracts.TargetPrepare
		req.Stage = target.String()
		req.Performed = false

		return c.Send(target, req)

	case "prepared":
		target := contracts.TargetProcess
		req.Stage = target.String()
		req.Performed = false

		return c.Send(target, req)

	case "processed":
		target := contracts.TargetComplete
		req.Stage = target.String()
		req.Performed = false

		return c.Send(target, req)

	default:
		return fmt.Errorf("[Controller] unexpected request: %v", message)
	}
}
