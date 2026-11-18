package webserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Sagadark666/go_shared_module/pkg/logging"
)

type middlewareLogRecorder struct{ entry logging.LogEntry }

func (r *middlewareLogRecorder) Format(entry logging.LogEntry) ([]byte, error) {
	r.entry = entry
	return nil, nil
}

func TestHTTPLoggingFieldsRemainStructured(t *testing.T) {
	recorder := &middlewareLogRecorder{}
	server := &Server{logger: logging.New(logging.Config{Output: io.Discard, Formatter: recorder})}
	request := httptest.NewRequest(http.MethodGet, "/example?ignored=true", nil)
	request.RemoteAddr = "192.0.2.10:1234"
	request.Header.Set("User-Agent", "logging-test")
	server.loggingMiddleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted) })).ServeHTTP(httptest.NewRecorder(), request)
	entry := recorder.entry
	if entry.Message != "Petición HTTP" || strings.Contains(entry.Message, "%!") {
		t.Fatal(entry.Message)
	}
	want := map[string]interface{}{"method": "GET", "path": "/example", "status": http.StatusAccepted, "ip": "192.0.2.10:1234", "user_agent": "logging-test"}
	for key, value := range want {
		if !reflect.DeepEqual(entry.Fields[key], value) {
			t.Fatalf("%s: got %v, want %v", key, entry.Fields[key], value)
		}
	}
	if _, ok := entry.Fields["duration"].(time.Duration); !ok || len(entry.Fields) != 6 {
		t.Fatal(entry.Fields)
	}
}
