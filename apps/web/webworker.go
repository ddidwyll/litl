package web

import (
	"encoding/json"
	"fmt"
	"net/http"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
)

type WebPoolWorker struct {
	act.WebWorker
}

func (ww *WebPoolWorker) HandlePost(_ gen.PID, w respWriter, r *httpReq) error {
	var req reqInput

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return nil
	}

	ww.Log().Info("dialog: %v", req.Dialog)

	if err := ww.sendEvent(req); err != nil {
		http.Error(w, "Unexpected internal error", http.StatusBadRequest)
		return fmt.Errorf("[WebPoolWorker] failed to send request: %s", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	resp := map[string]any{"ack": "ok"}
	return json.NewEncoder(w).Encode(resp)
}

func (ww *WebPoolWorker) sendEvent(r reqInput) error {
	return ww.Send(producer, genReq{Input: r})
}
