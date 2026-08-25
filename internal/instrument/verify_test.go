package instrument_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wyw14/cry-123/internal/api"
)

func TestConcurrentInstrumentChangesKeepFocalZoneExclusive(t *testing.T) {
	system, err := api.NewSystem(t.TempDir())
	if err != nil {
		t.Fatalf("create system: %v", err)
	}
	defer system.Shutdown(context.Background())
	server := httptest.NewServer(system.Handler())
	defer server.Close()
	start := make(chan struct{})
	statuses := make(chan int, 2)
	for _, payload := range []map[string]string{{"port": "A", "instrument": "spectrograph"}, {"port": "B", "instrument": "imager"}} {
		payload := payload
		go func() {
			<-start
			body, _ := json.Marshal(payload)
			response, requestErr := http.Post(server.URL+"/api/instruments/change", "application/json", bytes.NewReader(body))
			if requestErr != nil {
				statuses <- 0
				return
			}
			defer response.Body.Close()
			statuses <- response.StatusCode
		}()
	}
	close(start)
	accepted := 0
	conflicts := 0
	for range 2 {
		switch <-statuses {
		case http.StatusAccepted:
			accepted++
		case http.StatusConflict:
			conflicts++
		}
	}
	if accepted != 1 || conflicts != 1 {
		t.Fatalf("parallel changes escaped exclusivity: accepted=%d conflicts=%d", accepted, conflicts)
	}
	snapshot := system.Resources.Snapshot()
	if len(snapshot.ActiveOwners()) != 1 || system.Instruments.Owner() == "" {
		t.Fatalf("unexpected focal zone owners: %+v", snapshot.Owners)
	}
}
