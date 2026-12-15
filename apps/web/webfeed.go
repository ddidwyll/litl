package web

import (
	"errors"
	"fmt"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
	"ergo.services/meta/sse"
)

type WebFeed struct {
	act.Actor
	connections map[gen.Alias]bool
	aliases     map[string]gen.Alias
	counter     int64
}

func (f *WebFeed) Init(args ...any) error {
	f.connections = make(map[gen.Alias]bool)
	f.aliases = make(map[string]gen.Alias)
	f.Log().Info("[WebFeed] started")
	return nil
}

func (f *WebFeed) HandleMessage(_ gen.PID, message any) error {
	switch m := message.(type) {
	case sse.MessageConnect:
		return f.handleConnect(m)

	case sse.MessageDisconnect:
		f.Log().Debug("[WebFeed] client disconnected: %s", m.ID)
		delete(f.connections, m.ID)
		delete(f.aliases, m.ID.String())

	case sse.MessageLastEventID:
		f.Log().Debug("[WebFeed] client reconnected: %s", m.LastEventID)

	case genReq:
		f.broadcastString(m.Output.Text)

	default:
		err := fmt.Sprintf("[WebFeed] unexpected message: %#v", message)
		return errors.New(err)
	}

	return nil
}

func (f *WebFeed) HandleCall(_ gen.PID, _ gen.Ref, request any) (any, error) {
	switch s := request.(type) {
	case string:
		return f.broadcastString(s), nil
	default:
		err := fmt.Sprintf("[WebFeed] unexpected request: %#v", request)
		return nil, errors.New(err)
	}
}

func (f *WebFeed) handleConnect(m sse.MessageConnect) error {
	f.Log().Debug("[WebFeed] client connected: %s (%s)", m.ID, m.RemoteAddr)

	idStr := m.Request.URL.Query().Get("ID")
	f.connections[m.ID] = true
	f.aliases[idStr] = m.ID

	initMsg := sse.Message{
		Event: "init",
		Data:  []byte("GO!"),
		MsgID: fmt.Sprintf("%d", f.counter),
	}

	return f.SendAlias(m.ID, initMsg)
}

func (f *WebFeed) broadcastString(data string) error {
	message := sse.Message{
		Event: "data",
		Data:  []byte(data),
		MsgID: fmt.Sprintf("%d", f.counter),
	}

	for alias := range f.connections {
		if err := f.SendAlias(alias, message); err != nil {
			return err
		}
	}

	f.counter += 1
	return nil
}
