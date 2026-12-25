package bus

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	wserror "github.com/ws-base-libs/ws-error-go"
)

func closeBus(t *testing.T, b *Bus) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := b.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func code(t *testing.T, err error) ErrorCode {
	t.Helper()
	var e *wserror.Error[ErrorCode]
	if !errors.As(err, &e) {
		t.Fatalf("not a bus error: %v", err)
	}
	return e.Code
}

func TestPublishOrderAndFiltering(t *testing.T) {
	b := New()
	var specific, all []string
	b.Subscribe("specific", []string{"a.done"}, 100, func(_ context.Context, ev Event) {
		specific = append(specific, ev.CorrelationID)
	})
	b.Subscribe("all", []string{Wildcard}, 100, func(_ context.Context, ev Event) {
		if ev.Timestamp.IsZero() {
			t.Error("timestamp not set")
		}
		all = append(all, ev.CorrelationID)
	})
	for _, id := range []string{"1", "2", "3"} {
		b.Publish(Event{Kind: "a.done", CorrelationID: id})
	}
	b.Publish(Event{Kind: "b.done", CorrelationID: "4"})
	closeBus(t, b) // drains and joins, so the slices are safe to read

	if got := len(specific); got != 3 || specific[0] != "1" || specific[2] != "3" {
		t.Errorf("specific = %v", specific)
	}
	if len(all) != 4 || all[3] != "4" {
		t.Errorf("all = %v", all)
	}
	b.Publish(Event{Kind: "a.done"}) // no-op after close
}

func TestOverflowDoesNotBlockPublisher(t *testing.T) {
	var hooked atomic.Uint64
	b := New(WithOverflowHook(func(_ string, _ Event, total uint64) { hooked.Store(total) }))
	entered, release := make(chan struct{}), make(chan struct{})
	var handled atomic.Int64
	b.Subscribe("slow", []string{"x"}, 2, func(context.Context, Event) {
		if handled.Add(1) == 1 {
			close(entered)
			<-release
		}
	})
	b.Publish(Event{Kind: "x"})
	<-entered
	for range 5 {
		b.Publish(Event{Kind: "x"})
	}
	if b.Dropped("slow") != 3 || hooked.Load() != 3 {
		t.Errorf("dropped = %d, hook = %d, want 3", b.Dropped("slow"), hooked.Load())
	}
	close(release)
	closeBus(t, b)
	if handled.Load() != 3 {
		t.Errorf("handled = %d, want 3", handled.Load())
	}
}

func TestCommandDispatch(t *testing.T) {
	b := New()
	defer closeBus(t, b)
	echo := func(_ context.Context, cmd Command) (any, error) { return cmd.Payload, nil }
	if err := b.RegisterCommand("Echo", echo); err != nil {
		t.Fatal(err)
	}
	if got := code(t, b.RegisterCommand("Echo", echo)); got != ErrCodeDuplicateCommand {
		t.Errorf("duplicate code = %s", got)
	}
	out, err := b.Dispatch(context.Background(), Command{Name: "Echo", Payload: 7})
	if err != nil || out != 7 {
		t.Errorf("Dispatch = %v, %v", out, err)
	}
	_, err = b.Dispatch(context.Background(), Command{Name: "Nope"})
	if got := code(t, err); got != ErrCodeUnknownCommand {
		t.Errorf("unknown code = %s", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := b.Dispatch(ctx, Command{Name: "Echo"}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled dispatch = %v", err)
	}
}

func TestPanicRecovery(t *testing.T) {
	details := make(chan ErrorDetail, 2)
	b := New(WithPanicHook(func(d ErrorDetail) {
		details <- d
		panic("hook panic is contained too")
	}))
	delivered := make(chan string, 1)
	b.Subscribe("boom", []string{"x"}, 4, func(_ context.Context, ev Event) {
		if ev.CorrelationID == "bad" {
			panic("kaboom")
		}
		delivered <- ev.CorrelationID
	})
	if err := b.RegisterCommand("Boom", func(context.Context, Command) (any, error) { panic("cmd") }); err != nil {
		t.Fatal(err)
	}
	b.Publish(Event{Kind: "x", CorrelationID: "bad"})
	b.Publish(Event{Kind: "x", CorrelationID: "good"})
	if got := <-delivered; got != "good" {
		t.Errorf("delivered = %q", got)
	}
	_, err := b.Dispatch(context.Background(), Command{Name: "Boom"})
	if got := code(t, err); got != ErrCodeHandlerPanic {
		t.Errorf("code = %s", got)
	}
	for range 2 {
		if d := <-details; d.Severity != SeverityFatal || d.Code != string(ErrCodeHandlerPanic) {
			t.Errorf("detail = %+v", d)
		}
	}
	closeBus(t, b)
}

func TestCloseTimeout(t *testing.T) {
	b := New()
	entered := make(chan struct{})
	b.Subscribe("stuck", []string{"x"}, 1, func(ctx context.Context, _ Event) {
		close(entered)
		<-ctx.Done()
	})
	b.Publish(Event{Kind: "x"})
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := b.Close(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Close = %v, want deadline exceeded", err)
	}
	closeBus(t, b) // the handler context was cancelled, so the join now finishes
}

func TestUnsubscribe(t *testing.T) {
	b := New()
	var count atomic.Int64
	var unsubscribe func()
	ready, done := make(chan struct{}), make(chan struct{})
	unsubscribe = b.Subscribe("self", []string{"x"}, 8, func(context.Context, Event) {
		<-ready
		count.Add(1)
		unsubscribe() // safe from inside the handler
		unsubscribe() // idempotent
		close(done)
	})
	b.Publish(Event{Kind: "x"})
	b.Publish(Event{Kind: "x"})
	close(ready)
	<-done
	b.Publish(Event{Kind: "x"})
	closeBus(t, b)
	if count.Load() != 1 {
		t.Errorf("count = %d, want 1", count.Load())
	}
}

func TestConcurrentPublishSubscribe(t *testing.T) {
	b := New()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				unsubscribe := b.Subscribe("s", []string{Wildcard}, 4, func(context.Context, Event) {})
				b.Publish(Event{Kind: "x"})
				unsubscribe()
			}
		})
		wg.Go(func() {
			for range 200 {
				b.Publish(Event{Kind: "y"})
				_ = b.Dropped("s")
			}
		})
	}
	wg.Wait()
	closeBus(t, b)
}
