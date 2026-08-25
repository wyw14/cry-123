package api

import (
	"net/http"

	"github.com/google/uuid"
)

func (system *System) instrumentStatus(writer http.ResponseWriter, request *http.Request) {
	states := system.Instruments.List()
	writeJSON(writer, http.StatusOK, map[string]any{
		"count":     len(states),
		"owner":     system.Instruments.Owner(),
		"pose":      system.Pose.Current(),
		"changes":   states,
		"resources": system.Resources.Snapshot(),
	})
}

type instrumentRequest struct {
	Port       string `json:"port"`
	Instrument string `json:"instrument"`
}

func (system *System) beginInstrumentChange(writer http.ResponseWriter, request *http.Request) {
	var input instrumentRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, err := system.Instruments.Begin(input.Port, input.Instrument)
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]any{"state": state, "error": err.Error()})
		return
	}
	system.record("instrument.change", uuid.NewString(), map[string]any{"state": state})
	writeJSON(writer, http.StatusAccepted, state)
}

type advanceRequest struct {
	ID string `json:"id"`
}

func (system *System) advanceInstrumentChange(writer http.ResponseWriter, request *http.Request) {
	var input advanceRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, err := system.Instruments.Advance(input.ID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	system.record("instrument.advance", uuid.NewString(), map[string]any{"state": state})
	writeJSON(writer, http.StatusOK, state)
}
