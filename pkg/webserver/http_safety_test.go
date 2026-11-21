package webserver

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sagadark666/go_shared_module/pkg/logging"
)

func TestCORSOriginsAndPreflight(t *testing.T) {
	for _, tc := range []struct {
		name                                              string
		origins                                           []string
		origin, method, requestedMethod, requestedHeaders string
		status                                            int
		allow, credentials                                string
	}{
		{"empty", nil, "https://allowed.example", "OPTIONS", "POST", "", 403, "", ""},
		{"wildcard", []string{"*"}, "https://allowed.example", "OPTIONS", "POST", "Authorization", 204, "*", ""},
		{"explicit", []string{"https://allowed.example"}, "https://allowed.example", "OPTIONS", "GET", "", 204, "https://allowed.example", "true"},
		{"denied", []string{"https://allowed.example"}, "https://denied.example", "OPTIONS", "GET", "", 403, "", ""},
		{"bad-method", []string{"*"}, "https://allowed.example", "OPTIONS", "TRACE", "", 403, "", ""},
		{"bad-header", []string{"*"}, "https://allowed.example", "OPTIONS", "POST", "X-Private", 403, "", ""},
		{"ordinary-options", nil, "", "OPTIONS", "", "", 200, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := New(&Config{EnableCORS: true, CORSOrigins: tc.origins})
			calls := 0
			handler := server.corsMiddleware()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.Write([]byte("ok")) }))
			req := httptest.NewRequest(tc.method, "/", nil)
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Access-Control-Request-Method", tc.requestedMethod)
			req.Header.Set("Access-Control-Request-Headers", tc.requestedHeaders)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tc.status || w.Header().Get("Access-Control-Allow-Origin") != tc.allow || w.Header().Get("Access-Control-Allow-Credentials") != tc.credentials {
				t.Fatalf("status=%d headers=%v", w.Code, w.Header())
			}
			if len(w.Header().Values("Access-Control-Allow-Origin")) > 1 {
				t.Fatal("duplicate policy")
			}
			if tc.requestedMethod != "" && calls != 0 {
				t.Fatal("preflight invoked endpoint")
			}
		})
	}
}

func TestHTTPLoggingDoesNotCaptureCredentialsAndRecordsImplicitStatus(t *testing.T) {
	var output bytes.Buffer
	server := New(&Config{Logger: logging.New(logging.Config{Level: logging.INFO, Output: &output, Formatter: &logging.JSONFormatter{}})})
	r := httptest.NewRequest("POST", "/probe?password=private-value", strings.NewReader("private-value"))
	r.Header.Set("Authorization", "Bearer private-value")
	r.Header.Set("Cookie", "private-value")
	r.Header.Set("User-Agent", "private-value")
	r.Header.Set("Referer", "https://private-value")
	r.Pattern = "POST /probe"
	server.loggingMiddleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("private-value"))
		w.WriteHeader(500)
	})).ServeHTTP(httptest.NewRecorder(), r)
	if strings.Contains(output.String(), "private-value") || !strings.Contains(output.String(), `"status":200`) {
		t.Fatalf("unsafe/incorrect request log: %s", output.String())
	}
}

func TestResponseWrapperPreservesControllerAndFirstStatus(t *testing.T) {
	underlying := httptest.NewRecorder()
	w := &responseWriterWrapper{ResponseWriter: underlying}
	if w.Unwrap() != underlying {
		t.Fatal("writer inaccessible")
	}
	if err := http.NewResponseController(w).Flush(); err != nil {
		t.Fatal(err)
	}
	w.WriteHeader(500)
	if w.status != 200 || underlying.Code != 200 || !underlying.Flushed {
		t.Fatal("implicit status or flush broken")
	}
}

func TestServerErrorsDoNotExposeDetails(t *testing.T) {
	w := httptest.NewRecorder()
	NewContext(w, httptest.NewRequest("GET", "/", nil)).Error(500, "private-host-password")
	if w.Code != 500 || strings.Contains(w.Body.String(), "private-host-password") {
		t.Fatal("server error leaked")
	}
}

type nonFlushingWriter struct {
	header http.Header
	body   bytes.Buffer
}

func (w *nonFlushingWriter) Header() http.Header         { return w.header }
func (w *nonFlushingWriter) WriteHeader(int)             {}
func (w *nonFlushingWriter) Write(p []byte) (int, error) { return w.body.Write(p) }

func TestResponseWrapperPreservesUnsupportedFlush(t *testing.T) {
	w := &responseWriterWrapper{ResponseWriter: &nonFlushingWriter{header: make(http.Header)}}
	if err := http.NewResponseController(w).Flush(); err == nil {
		t.Fatal("unsupported flush reported success")
	}
}
