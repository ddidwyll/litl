package web

import (
	"encoding/json"
	"net/http"
	"time"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
	"ergo.services/ergo/meta"
	"ergo.services/meta/sse"
)

type WebServer struct {
	act.Actor
}

func (s *WebServer) Init(_ ...any) error {
	refusalHandler := func(w respWriter, r *httpReq, status int, err error) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
	}

	webHandlerOptions := meta.WebHandlerOptions{
		Worker:         "webpool",
		RequestTimeout: 5 * time.Second,
		Refusal:        refusalHandler,
	}

	handler := meta.CreateWebHandler(webHandlerOptions)
	if _, err := s.SpawnMeta(handler, gen.MetaOptions{}); err != nil {
		return err
	}

	feedHandler := sse.CreateHandler(sse.HandlerOptions{
		ProcessPool: []gen.Atom{"webfeed"},
		Heartbeat:   15 * time.Second,
	})

	if _, err := s.SpawnMeta(feedHandler, gen.MetaOptions{}); err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.Handle("/request", handler)
	mux.Handle("/feed", feedHandler)

	webServerOptions := meta.WebServerOptions{
		Host:    "localhost",
		Port:    4243,
		Handler: mux,
	}

	server, err := meta.CreateWebServer(webServerOptions)
	if err != nil {
		return err
	}

	if _, err = s.SpawnMeta(server, gen.MetaOptions{}); err != nil {
		server.Terminate(err)
		return err
	}

	s.Log().Info("[WebServer] started: http://localhost:4243")
	return nil
}
