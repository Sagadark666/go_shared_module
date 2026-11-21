package httpclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Sagadark666/go_shared_module/pkg/logging"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		defer r.Body.Close()
	}
	return f(r)
}

type temporaryFailure struct{}

func (temporaryFailure) Error() string   { return "temporary transport failure" }
func (temporaryFailure) Timeout() bool   { return true }
func (temporaryFailure) Temporary() bool { return true }

type trackedBody struct {
	reader        io.Reader
	reads, closes atomic.Int32
}

func (b *trackedBody) Read(p []byte) (int, error) {
	b.reads.Add(1)
	if b.closes.Load() != 0 {
		return 0, errors.New("body already closed")
	}
	return b.reader.Read(p)
}
func (b *trackedBody) Close() error { b.closes.Add(1); return nil }
func response(code int, body io.ReadCloser) *http.Response {
	return &http.Response{StatusCode: code, Header: make(http.Header), Body: body}
}
func retryClient(t *testing.T, transport http.RoundTripper) *Client {
	t.Helper()
	cfg := DefaultConfig()
	cfg.CircuitBreakerEnabled = false
	cfg.RetryCount = 2
	cfg.RetryWaitMin = time.Millisecond
	cfg.RetryWaitMax = time.Millisecond
	cfg.EnableErrorLogging = false
	cfg.EnableRetryLogging = false
	cfg.EnableSlowRequestLogging = false
	cfg.Logger = logging.New(logging.Config{Output: io.Discard, Formatter: &logging.JSONFormatter{}})
	client := New(cfg)
	if transport != nil {
		client.httpClient.Transport = transport
	}
	t.Cleanup(client.httpClient.CloseIdleConnections)
	return client
}
func TestRetryMethodAndStatusPolicy(t *testing.T) {
	for _, tc := range []struct {
		method     string
		code, want int
	}{
		{"GET", 503, 3}, {"HEAD", 502, 3}, {"PUT", 500, 3}, {"DELETE", 504, 3}, {"OPTIONS", 429, 3}, {"GET", 408, 3},
		{"POST", 503, 1}, {"PATCH", 503, 1}, {"CONNECT", 503, 1}, {"GET", 400, 1}, {"GET", 401, 1}, {"GET", 404, 1}, {"GET", 501, 1}, {"GET", 505, 1}, {"GET", 200, 1},
	} {
		t.Run(tc.method+http.StatusText(tc.code), func(t *testing.T) {
			calls := 0
			client := retryClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				return response(tc.code, io.NopCloser(strings.NewReader("final"))), nil
			}))
			result, err := client.Do(context.Background(), &Request{Method: tc.method, URL: "http://service.invalid", Headers: map[string]string{"Idempotency-Key": "not-proof-of-deduplication"}})
			if err != nil || result == nil || result.StatusCode != tc.code || string(result.Body) != "final" {
				t.Fatalf("response=%v err=%v", result, err)
			}
			if calls != tc.want {
				t.Fatalf("attempts=%d want=%d", calls, tc.want)
			}
		})
	}
}
func TestRetryBodyReplayAndOwnership(t *testing.T) {
	for _, tc := range []struct {
		name string
		body any
		want int
	}{
		{"bytes", []byte("original-body"), 2}, {"reader", strings.NewReader("original-body"), 2},
		{"json", map[string]string{"value": "original-body"}, 2},
		{"non-replayable", &trackedBody{reader: strings.NewReader("original-body")}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var bodies []string
			intermediate := &trackedBody{reader: strings.NewReader("intermediate")}
			final := &trackedBody{reader: strings.NewReader("final-response")}
			client := retryClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
				data, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				bodies = append(bodies, string(data))
				if len(bodies) == 1 {
					return response(503, intermediate), nil
				}
				return response(200, final), nil
			}))
			result, err := client.Put(context.Background(), "http://service.invalid", tc.body, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(bodies) != tc.want {
				t.Fatalf("attempts=%d want=%d", len(bodies), tc.want)
			}
			if tc.want == 2 {
				if bodies[0] == "" || bodies[0] != bodies[1] {
					t.Fatalf("body changed: %q", bodies)
				}
				if intermediate.reads.Load() != 0 || intermediate.closes.Load() != 1 {
					t.Fatal("retried response was consumed or not closed")
				}
				if string(result.Body) != "final-response" || final.closes.Load() != 1 || final.reads.Load() == 0 {
					t.Fatal("final buffered response ownership lost")
				}
			} else if string(result.Body) != "intermediate" {
				t.Fatal("non-replayable request lost its final response")
			}
		})
	}
}
func TestRetryTransportErrors(t *testing.T) {
	permanent := errors.New("permanent transport error")
	for _, tc := range []struct {
		method string
		err    error
		want   int
	}{{"GET", temporaryFailure{}, 3}, {"POST", temporaryFailure{}, 1}, {"GET", permanent, 1}, {"GET", context.Canceled, 1}, {"GET", context.DeadlineExceeded, 1}} {
		calls := 0
		client := retryClient(t, roundTripFunc(func(*http.Request) (*http.Response, error) { calls++; return nil, tc.err }))
		_, err := client.Do(context.Background(), &Request{Method: tc.method, URL: "http://service.invalid"})
		if !errors.Is(err, tc.err) || calls != tc.want {
			t.Fatalf("%s attempts=%d want=%d error=%v", tc.method, calls, tc.want, err)
		}
	}
}
func TestRetryCancellation(t *testing.T) {
	for _, mode := range []string{"before", "attempt", "backoff", "deadline", "deadline-backoff"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if mode == "deadline" || mode == "deadline-backoff" {
				var deadlineCancel context.CancelFunc
				ctx, deadlineCancel = context.WithTimeout(context.Background(), 100*time.Millisecond)
				defer deadlineCancel()
			}
			var calls atomic.Int32
			entered := make(chan struct{})
			closed := make(chan struct{})
			client := retryClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls.Add(1)
				close(entered)
				if mode == "attempt" || mode == "deadline" {
					<-r.Context().Done()
					return nil, r.Context().Err()
				}
				return response(503, &signalBody{closed: closed}), nil
			}))
			client.config.RetryWaitMin = 10 * time.Second
			client.config.RetryWaitMax = 10 * time.Second
			if mode == "before" {
				cancel()
			}
			result := make(chan error, 1)
			go func() { _, err := client.Get(ctx, "http://service.invalid", nil); result <- err }()
			if mode == "attempt" || mode == "backoff" {
				select {
				case <-entered:
				case <-time.After(time.Second):
					t.Fatal("attempt did not start")
				}
				if mode == "backoff" {
					select {
					case <-closed:
					case <-time.After(time.Second):
						t.Fatal("intermediate response not released")
					}
				}
				cancel()
			}
			select {
			case err := <-result:
				want := context.Canceled
				if mode == "deadline" || mode == "deadline-backoff" {
					want = context.DeadlineExceeded
				}
				if !errors.Is(err, want) {
					t.Fatalf("error=%v", err)
				}
			case <-time.After(time.Second):
				t.Fatal("cancellation/deadline did not stop request")
			}
			want := int32(1)
			if mode == "before" {
				want = 0
			}
			if calls.Load() != want {
				t.Fatalf("attempts=%d want=%d", calls.Load(), want)
			}
		})
	}
}

type signalBody struct{ closed chan struct{} }

func (*signalBody) Read([]byte) (int, error) { return 0, io.EOF }
func (b *signalBody) Close() error           { close(b.closed); return nil }
func TestRetryHTTPServer(t *testing.T) {
	var calls atomic.Int32
	var received []string
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		mu.Lock()
		received = append(received, string(data))
		mu.Unlock()
		if calls.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte("done"))
	}))
	defer server.Close()
	client := retryClient(t, nil)
	result, err := client.Put(context.Background(), server.URL, []byte("same-body"), nil)
	mu.Lock()
	defer mu.Unlock()
	if err != nil || result.StatusCode != 200 || !reflect.DeepEqual(received, []string{"same-body", "same-body"}) {
		t.Fatalf("result=%v err=%v bodies=%q", result, err, received)
	}
}

func TestRetryExplicitPermission(t *testing.T) {
	for _, method := range []string{"POST", "PATCH"} {
		var calls int
		client := retryClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			data, _ := io.ReadAll(r.Body)
			if string(data) != "payload" {
				t.Fatalf("body=%q", data)
			}
			return response(503, io.NopCloser(strings.NewReader("exhausted"))), nil
		}))
		result, err := client.Do(WithNonIdempotentRetries(context.Background()), &Request{Method: method, URL: "http://service.invalid", Body: []byte("payload")})
		if err != nil || calls != 3 || string(result.Body) != "exhausted" {
			t.Fatalf("calls=%d result=%v error=%v", calls, result, err)
		}
	}
}

func TestReplayPreparationFailure(t *testing.T) {
	original, _ := http.NewRequest("PUT", "http://service.invalid", strings.NewReader("payload"))
	failure := errors.New("replay failed")
	original.GetBody = func() (io.ReadCloser, error) { return nil, failure }
	if _, err := replayRequest(original); !errors.Is(err, failure) {
		t.Fatalf("error=%v", err)
	}
	original.GetBody = nil
	if _, err := replayRequest(original); err == nil {
		t.Fatal("accepted non-replayable body")
	}
}

func TestRetryBounds(t *testing.T) {
	for _, limit := range []int{-1, 0, 1, 3} {
		calls := 0
		client := retryClient(t, roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls++
			return nil, temporaryFailure{}
		}))
		client.config.RetryCount = limit
		_, err := client.Get(context.Background(), "http://service.invalid", nil)
		if err == nil || calls != max(0, limit)+1 {
			t.Fatalf("limit=%d calls=%d err=%v", limit, calls, err)
		}
	}
	cfg := DefaultConfig()
	cfg.RetryMaxWaitTime = time.Millisecond
	for i := 0; i < 1000; i++ {
		wait := calculateBackoff(cfg, int(^uint(0)>>1))
		if wait < 0 || wait > time.Millisecond {
			t.Fatalf("unbounded wait=%v", wait)
		}
	}
}

func TestRetryPermissionStillRequiresReplayableBody(t *testing.T) {
	calls := 0
	source := &trackedBody{reader: strings.NewReader("once")}
	client := retryClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if _, err := io.ReadAll(r.Body); err != nil {
			t.Fatal(err)
		}
		return response(503, io.NopCloser(strings.NewReader("terminal"))), nil
	}))
	result, err := client.Do(WithNonIdempotentRetries(context.Background()), &Request{
		Method: "POST", URL: "http://service.invalid", Body: source,
	})
	if err != nil || calls != 1 || string(result.Body) != "terminal" {
		t.Fatalf("calls=%d response=%v error=%v", calls, result, err)
	}
	if source.closes.Load() != 1 {
		t.Fatalf("body closed %d times", source.closes.Load())
	}
}

// A key supplied by a caller must not make net/http treat an unsafe request as
// replayable on a reused connection, including when its body is empty.
func TestUnsafeRequestTransportReplayPermission(t *testing.T) {
	for _, body := range []any{nil, []byte("payload")} {
		client := retryClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.GetBody != nil || r.Body == nil || r.Body == http.NoBody {
				t.Fatal("unsafe request advertised transport replay permission")
			}
			data, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			if body != nil && string(data) != "payload" {
				t.Fatalf("body=%q", data)
			}
			return response(200, io.NopCloser(strings.NewReader("ok"))), nil
		}))
		_, err := client.Do(context.Background(), &Request{Method: "POST", URL: "http://service.invalid", Body: body, Headers: map[string]string{"Idempotency-Key": "not-permission"}})
		if err != nil {
			t.Fatal(err)
		}
	}
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

func TestRetryResponseReadFailure(t *testing.T) {
	for _, status := range []int{200, 400, 501} {
		calls := 0
		broken := &trackedBody{reader: failingReader{temporaryFailure{}}}
		client := retryClient(t, roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				return response(status, broken), nil
			}
			return response(200, io.NopCloser(strings.NewReader("complete"))), nil
		}))
		result, err := client.Get(context.Background(), "http://service.invalid", nil)
		if status == 200 {
			if err != nil || calls != 2 || string(result.Body) != "complete" {
				t.Fatalf("calls=%d result=%v err=%v", calls, result, err)
			}
		} else if err == nil || calls != 1 {
			t.Fatalf("retried permanent HTTP failure: calls=%d err=%v", calls, err)
		}
		if broken.closes.Load() != 1 {
			t.Fatalf("failed response closed %d times", broken.closes.Load())
		}
	}
}
