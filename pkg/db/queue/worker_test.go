package queue

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Sagadark666/go_shared_module/pkg/circuitbreaker"
	"github.com/redis/go-redis/v9"
)

// Intercept commands before any network I/O. This tests the actual queue decode
// and breaker path without depending on a workstation Redis instance.
type commandHook struct {
	process func(context.Context, redis.Cmder) error
}

func (h commandHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("unexpected network access")
	}
}
func (h commandHook) ProcessHook(redis.ProcessHook) redis.ProcessHook { return h.process }
func (h commandHook) ProcessPipelineHook(redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(context.Context, []redis.Cmder) error { return errors.New("unexpected pipeline") }
}

func testQueue(t *testing.T, process func(context.Context, redis.Cmder) error) *Queue {
	t.Helper()
	client := redis.NewClient(&redis.Options{MaxRetries: -1})
	client.AddHook(commandHook{process})
	t.Cleanup(func() { client.Close() })
	return NewQueue("queue:test", &QueueRedisConfig{RedisClient: client})
}
func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for worker event")
		var zero T
		return zero
	}
}
func workerContext(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx, cancel
}
func options() *WorkerOptions {
	return &WorkerOptions{PollInterval: time.Millisecond, RetryCount: 3, RetryDelay: time.Millisecond}
}
func popHook(payloads ...string) func(context.Context, redis.Cmder) error {
	var mu sync.Mutex
	return func(ctx context.Context, cmd redis.Cmder) error {
		mu.Lock()
		defer mu.Unlock()
		if cmd.Name() != "rpop" {
			return errors.New("unexpected command: " + cmd.Name())
		}
		if len(payloads) == 0 {
			return redis.Nil
		}
		cmd.(*redis.StringCmd).SetVal(payloads[0])
		payloads = payloads[1:]
		return nil
	}
}

type testJob struct {
	ID       int
	Optional string
	Values   []int
}

func TestQueueNames(t *testing.T) {
	for _, tc := range []struct{ input, key string }{{"", ""}, {"a", "queue:a"}, {"jobs", "queue:jobs"}, {"abcdef", "queue:abcdef"}, {"queue:jobs", "queue:jobs"}, {"queue:", "queue:"}} {
		t.Run(tc.input, func(t *testing.T) {
			q := NewQueue(tc.input, &QueueRedisConfig{})
			if q.Name != tc.key {
				t.Fatalf("key=%q want %q", q.Name, tc.key)
			}
			if tc.input != "" {
				return
			}
			ctx := context.Background()
			var dest any
			checks := []func() error{
				func() error { return q.Enqueue(ctx, 1) },
				func() error { _, err := q.Dequeue(ctx, 0, &dest); return err },
				func() error { _, err := q.Length(ctx); return err },
				func() error { return q.Purge(ctx) }, func() error { return q.Peek(ctx, 1, &dest) },
				func() error { return q.Remove(ctx, 1) }, func() error { return q.Health(ctx) },
			}
			for _, check := range checks {
				if err := check(); err == nil {
					t.Fatal("empty name accepted by operation")
				}
			}
		})
	}
}

func TestWorkerJobIsolation(t *testing.T) {
	q := testQueue(t, popHook(`{"ID":1,"Optional":"first","Values":[1]}`, `{"ID":2}`))
	ctx, cancel := workerContext(t)
	jobs := make(chan *testJob, 2)
	prototype := &testJob{Optional: "prototype"}
	done := q.StartWorkerWithDone(ctx, func(item any) error { jobs <- item.(*testJob); return nil }, prototype, options())
	a, b := receive(t, jobs), receive(t, jobs)
	cancel()
	receive(t, done)
	if a == b || a == prototype || b == prototype {
		t.Fatal("job destination reused")
	}
	if b.Optional != "" || b.Values != nil || prototype.Optional != "prototype" {
		t.Fatalf("state leaked: %+v, prototype=%+v", b, prototype)
	}
}

func TestConcurrentWorkersIsolateSharedPrototype(t *testing.T) {
	q := testQueue(t, popHook(`{"ID":1}`, `{"ID":2}`))
	ctx, cancel := workerContext(t)
	entered := make(chan *testJob, 2)
	release := make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }); cancel() })
	processor := func(item any) error {
		job := item.(*testJob)
		entered <- job
		<-release
		job.Optional = "modified"
		return nil
	}
	prototype := &testJob{}
	d1 := q.StartWorkerWithDone(ctx, processor, prototype, options())
	d2 := q.StartWorkerWithDone(ctx, processor, prototype, options())
	a, b := receive(t, entered), receive(t, entered)
	if a == b || a == prototype || b == prototype {
		t.Fatal("workers share job state")
	}
	cancel()
	releaseOnce.Do(func() { close(release) })
	receive(t, d1)
	receive(t, d2)
	if prototype.Optional != "" {
		t.Fatal("prototype mutated")
	}
}

func TestWorkerDestinationTypes(t *testing.T) {
	for _, prototype := range []any{&map[string]int{}, &[]int{}, new(any), new(int), (*testJob)(nil)} {
		item, err := newWorkerItem(prototype)
		if err != nil || reflect.TypeOf(item) != reflect.TypeOf(prototype) || reflect.ValueOf(item).IsNil() {
			t.Fatalf("prototype %T: %v", prototype, err)
		}
	}
	for _, prototype := range []any{nil, 42, testJob{}} {
		if _, err := newWorkerItem(prototype); err == nil {
			t.Fatalf("accepted %T", prototype)
		}
	}
}

func TestWorkerCancellationBeforeDequeue(t *testing.T) {
	var calls atomic.Int32
	q := testQueue(t, func(context.Context, redis.Cmder) error { calls.Add(1); return redis.Nil })
	ctx, cancel := workerContext(t)
	cancel()
	done := q.StartWorkerWithDone(ctx, func(any) error { t.Error("processor called"); return nil }, &testJob{}, options())
	receive(t, done)
	if calls.Load() != 0 {
		t.Fatal("dequeue after cancellation")
	}
}

func TestWorkerCancellationWhileIdle(t *testing.T) {
	entered := make(chan struct{}, 1)
	q := testQueue(t, func(context.Context, redis.Cmder) error { entered <- struct{}{}; return redis.Nil })
	ctx, cancel := workerContext(t)
	opts := options()
	opts.PollInterval = time.Hour
	done := q.StartWorkerWithDone(ctx, func(any) error { t.Error("processor called"); return nil }, &testJob{}, opts)
	receive(t, entered)
	cancel()
	receive(t, done)
}

func TestWorkerCancellationDuringRetry(t *testing.T) {
	q := testQueue(t, popHook(`{"ID":1}`))
	ctx, cancel := workerContext(t)
	invoked := make(chan struct{}, 1)
	var calls, callbacks atomic.Int32
	opts := options()
	opts.RetryDelay = time.Hour
	opts.Callbacks.OnError = func(any, error) { callbacks.Add(1) }
	done := q.StartWorkerWithDone(ctx, func(any) error { calls.Add(1); invoked <- struct{}{}; return errors.New("retry") }, &testJob{}, opts)
	receive(t, invoked)
	cancel()
	receive(t, done)
	if calls.Load() != 1 || callbacks.Load() != 0 {
		t.Fatalf("calls=%d callbacks=%d", calls.Load(), callbacks.Load())
	}
}

func TestCancellationDoesNotSignalActiveProcessorStopped(t *testing.T) {
	q := testQueue(t, popHook(`{"ID":1}`))
	ctx, cancel := workerContext(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }); cancel() })
	done := q.StartWorkerWithDone(ctx, func(any) error { close(entered); <-release; return nil }, &testJob{}, options())
	receive(t, entered)
	cancel()
	select {
	case <-done:
		t.Fatal("termination signaled while processor active")
	default:
	}
	releaseOnce.Do(func() { close(release) })
	receive(t, done)
}

func TestWorkerCancellationAfterPopPreventsProcessing(t *testing.T) {
	ctx, cancel := workerContext(t)
	q := testQueue(t, func(_ context.Context, cmd redis.Cmder) error {
		cmd.(*redis.StringCmd).SetVal(`{"ID":1}`)
		cancel()
		return nil
	})
	done := q.StartWorkerWithDone(ctx, func(any) error { t.Error("processor admitted after cancel"); return nil }, &testJob{}, options())
	receive(t, done)
}

func TestLegacyRetryBudgetAndCallbacks(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "exhaustion"}[fail], func(t *testing.T) {
			q := testQueue(t, popHook(`{"ID":1}`))
			ctx, cancel := workerContext(t)
			var calls, success, failure int
			opts := options()
			opts.RetryCount = 2
			opts.Callbacks.OnSuccess = func(item any) {
				success++
				if item.(*testJob).Optional != "updated" {
					t.Error("callback lost mutation")
				}
				cancel()
			}
			opts.Callbacks.OnError = func(item any, err error) {
				failure++
				if err == nil {
					t.Error("missing failure")
				}
				cancel()
			}
			done := q.StartWorkerWithDone(ctx, func(item any) error {
				calls++
				item.(*testJob).Optional = "updated"
				if fail || calls < 3 {
					return errors.New("failure")
				}
				return nil
			}, &testJob{}, opts)
			receive(t, done)
			if calls != 3 || success != map[bool]int{false: 1, true: 0}[fail] || failure != map[bool]int{false: 0, true: 1}[fail] {
				t.Fatalf("calls/success/failure=%d/%d/%d", calls, success, failure)
			}
		})
	}
}

func TestWorkerBreakerRecoversWithoutHealth(t *testing.T) {
	var calls atomic.Int32
	var halfOpenSuccesses atomic.Int32
	states := make(chan circuitbreaker.State, 20)
	ctx, cancel := workerContext(t)
	var q *Queue
	q = testQueue(t, func(_ context.Context, cmd redis.Cmder) error {
		n := calls.Add(1)
		state := q.circuitBreaker.GetState()
		if n == 1 || n == 2 {
			return errors.New("storage unavailable")
		}
		if state == circuitbreaker.StateHalfOpen {
			halfOpenSuccesses.Add(1)
		}
		if n < 5 {
			return redis.Nil
		}
		cmd.(*redis.StringCmd).SetVal(`{"ID":1}`)
		return nil
	})
	q.circuitBreaker = circuitbreaker.New(&circuitbreaker.Config{MaxFailures: 1, Timeout: 5 * time.Millisecond, ResetTimeout: time.Hour, MaxTestRequests: 3,
		OnStateChange: func(_ string, _, to circuitbreaker.State) { states <- to }})
	done := q.StartWorkerWithDone(ctx, func(any) error { cancel(); return nil }, &testJob{}, options())
	receive(t, done)
	if calls.Load() != 5 || halfOpenSuccesses.Load() != 3 || q.circuitBreaker.GetState() != circuitbreaker.StateClosed {
		t.Fatalf("calls=%d halfopen=%d state=%v", calls.Load(), halfOpenSuccesses.Load(), q.circuitBreaker.GetState())
	}
	// First claim failure opens; first half-open failure reopens; next probes close.
	counts := map[circuitbreaker.State]int{}
	for i := 0; i < 5; i++ {
		counts[receive(t, states)]++
	}
	if counts[circuitbreaker.StateOpen] != 2 || counts[circuitbreaker.StateHalfOpen] != 2 || counts[circuitbreaker.StateClosed] != 1 {
		t.Fatalf("transitions: %v", counts)
	}
}

func TestWorkerCancellationDuringBreakerWait(t *testing.T) {
	failed := make(chan struct{}, 1)
	q := testQueue(t, func(context.Context, redis.Cmder) error { failed <- struct{}{}; return errors.New("offline") })
	q.circuitBreaker = circuitbreaker.New(&circuitbreaker.Config{MaxFailures: 1, Timeout: time.Hour})
	ctx, cancel := workerContext(t)
	opts := options()
	opts.PollInterval = time.Hour
	done := q.StartWorkerWithDone(ctx, func(any) error { t.Error("processor called"); return nil }, &testJob{}, opts)
	receive(t, failed)
	cancel()
	receive(t, done)
	if q.circuitBreaker.GetState() != circuitbreaker.StateOpen {
		t.Fatal("breaker unexpectedly reset")
	}
}

func TestLegacyDequeueStillRemovesBeforeDecode(t *testing.T) {
	q := testQueue(t, popHook(`invalid JSON`, `{"ID":2}`))
	var job testJob
	if ok, err := q.Dequeue(context.Background(), 0, &job); ok || err == nil {
		t.Fatal("expected decode error")
	}
	if ok, err := q.Dequeue(context.Background(), 0, &job); !ok || err != nil || job.ID != 2 {
		t.Fatalf("second pop: %+v %v", job, err)
	}
	if ok, err := q.Dequeue(context.Background(), 0, &job); ok || err != nil {
		t.Fatal("removed jobs reappeared")
	}
}

func TestLegacyStartWorkerSignature(t *testing.T) {
	var start func(context.Context, Processor, interface{}, *WorkerOptions) = testQueue(t, popHook()).StartWorker
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start(ctx, func(any) error { return nil }, new(json.RawMessage), options())
}

func TestWorkerCancellationInsideFailedAttempt(t *testing.T) {
	q := testQueue(t, popHook(`{"ID":1}`, `{"ID":2}`))
	ctx, cancel := workerContext(t)
	var calls, failures int
	opts := options()
	opts.Callbacks.OnError = func(any, error) { failures++ }
	done := q.StartWorkerWithDone(ctx, func(any) error { calls++; cancel(); return errors.New("failed while canceling") }, &testJob{}, opts)
	receive(t, done)
	if calls != 1 || failures != 0 {
		t.Fatalf("attempts=%d exhaustion callbacks=%d", calls, failures)
	}
	var next testJob
	if ok, err := q.Dequeue(context.Background(), 0, &next); !ok || err != nil || next.ID != 2 {
		t.Fatalf("worker admitted next job: %+v, %v", next, err)
	}
}

func TestInvalidWorkerPrototypeTerminatesBeforeDequeue(t *testing.T) {
	var calls atomic.Int32
	q := testQueue(t, func(context.Context, redis.Cmder) error { calls.Add(1); return redis.Nil })
	ctx, _ := workerContext(t)
	done := q.StartWorkerWithDone(ctx, func(any) error { t.Error("processor called"); return nil }, testJob{}, options())
	receive(t, done)
	if calls.Load() != 0 {
		t.Fatal("invalid worker removed a job")
	}
}

func TestWorkerDecodesPointerTypes(t *testing.T) {
	cases := []struct {
		prototype any
		payload   string
		want      any
	}{
		{new(map[string]int), `{"value":1}`, map[string]int{"value": 1}},
		{new([]int), `[1,2]`, []int{1, 2}},
		{new(int), `42`, 42},
		{new(any), `"value"`, any("value")},
		{new(json.RawMessage), `{"raw":true}`, json.RawMessage(`{"raw":true}`)},
	}
	for _, tc := range cases {
		t.Run(reflect.TypeOf(tc.prototype).String(), func(t *testing.T) {
			q := testQueue(t, popHook(tc.payload))
			ctx, cancel := workerContext(t)
			values := make(chan any, 1)
			done := q.StartWorkerWithDone(ctx, func(item any) error { values <- reflect.ValueOf(item).Elem().Interface(); cancel(); return nil }, tc.prototype, options())
			got := receive(t, values)
			receive(t, done)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v want %#v", got, tc.want)
			}
		})
	}
}
