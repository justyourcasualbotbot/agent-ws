// Package bus is a lightweight in-process event and command bus.
//
// Events are delivered asynchronously: each subscriber has a bounded queue and
// one goroutine that handles events serially in publish order. Publish never
// blocks; an event is dropped for a subscriber whose queue is full. Commands are
// handled synchronously by exactly one registered handler.
//
// Event payloads are shared between subscribers and must be treated as read-only.
package bus

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	wserror "github.com/ws-base-libs/ws-error-go"
)

// ErrorSeverity grades an ErrorDetail.
type ErrorSeverity string

// Error severities.
const (
	SeverityRecoverable ErrorSeverity = "recoverable"
	SeverityDegraded    ErrorSeverity = "degraded"
	SeverityFatal       ErrorSeverity = "fatal"
)

// ErrorCode classifies bus failures.
type ErrorCode string

// Bus error codes.
const (
	ErrCodeUnknownCommand   ErrorCode = "UnknownCommand"
	ErrCodeDuplicateCommand ErrorCode = "DuplicateCommand"
	ErrCodeInvalidCommand   ErrorCode = "InvalidCommand"
	ErrCodeHandlerPanic     ErrorCode = "HandlerPanic"
	ErrCodeClosed           ErrorCode = "BusClosed"
)

const errorSource = "bus"

// Default per-subscriber queue capacities.
const (
	CapacityWorkspace = 64
	CapacityPlan      = 64
	CapacitySync      = 256
	CapacityTransport = 256

	defaultCapacity = 64
)

// Wildcard subscribes to every event kind.
const Wildcard = "*"

// ErrorDetail is the wire form of a structured failure.
type ErrorDetail struct {
	Code     string        `json:"code"`
	Severity ErrorSeverity `json:"severity"`
	Message  string        `json:"message"`
	Source   string        `json:"source,omitempty"`
}

// Event is a past-tense notification.
type Event struct {
	Kind          string       `json:"kind"`
	Source        string       `json:"source"`
	Timestamp     time.Time    `json:"ts"`
	CorrelationID string       `json:"correlation_id,omitempty"`
	Payload       any          `json:"payload,omitempty"`
	Error         *ErrorDetail `json:"error,omitempty"`
}

// Command is an imperative request for a single handler.
type Command struct {
	Name          string    `json:"name"`
	Source        string    `json:"source"`
	Timestamp     time.Time `json:"ts"`
	CorrelationID string    `json:"correlation_id,omitempty"`
	Payload       any       `json:"payload,omitempty"`
}

// CommandHandler executes a command. It must honour ctx.
type CommandHandler func(ctx context.Context, cmd Command) (any, error)

// EventHandler consumes an event. ctx is cancelled when the bus closes.
type EventHandler func(ctx context.Context, ev Event)

// Option configures a Bus.
type Option func(*Bus)

// WithPanicHook sets a callback for recovered handler panics.
func WithPanicHook(hook func(ErrorDetail)) Option {
	return func(b *Bus) { b.panicHook = hook }
}

// WithOverflowHook sets a callback for dropped events. dropped is the running
// total for that subscriber name. The hook runs on the publisher's goroutine and
// must not block.
func WithOverflowHook(hook func(subscriber string, ev Event, dropped uint64)) Option {
	return func(b *Bus) { b.overflowHook = hook }
}

type subscriber struct {
	name    string
	kinds   []string
	events  chan Event
	quit    chan struct{}
	handler EventHandler
}

// Bus routes events and commands. Create it with New.
type Bus struct {
	mu       sync.RWMutex
	subs     map[*subscriber]struct{}
	commands map[string]CommandHandler
	closed   bool

	dropMu  sync.Mutex
	dropped map[string]uint64

	wg     sync.WaitGroup
	ctx    context.Context
	cancel context.CancelFunc

	panicHook    func(ErrorDetail)
	overflowHook func(string, Event, uint64)
}

// New returns an open Bus.
func New(opts ...Option) *Bus {
	ctx, cancel := context.WithCancel(context.Background())
	b := &Bus{
		subs:     make(map[*subscriber]struct{}),
		commands: make(map[string]CommandHandler),
		dropped:  make(map[string]uint64),
		ctx:      ctx,
		cancel:   cancel,
	}
	for _, opt := range opts {
		opt(b)
	}
	return b
}

// Subscribe delivers events of the given kinds (or Wildcard) to handler on a
// dedicated goroutine. A capacity <= 0 selects the default. unsubscribe is
// idempotent, discards queued events and does not wait for a running handler, so
// it is safe to call from inside one. Subscribing to a closed bus or with a nil
// handler does nothing.
func (b *Bus) Subscribe(subscriberName string, kinds []string, capacity int, handler EventHandler) (unsubscribe func()) {
	if capacity <= 0 {
		capacity = defaultCapacity
	}
	sub := &subscriber{
		name:    subscriberName,
		kinds:   slices.Clone(kinds),
		events:  make(chan Event, capacity),
		quit:    make(chan struct{}),
		handler: handler,
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed || handler == nil {
		return func() {}
	}
	b.subs[sub] = struct{}{}
	b.wg.Go(func() { b.run(sub) })

	return sync.OnceFunc(func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.subs, sub)
		close(sub.quit)
	})
}

func (b *Bus) run(sub *subscriber) {
	for {
		select {
		case <-sub.quit:
			return
		case ev, ok := <-sub.events:
			if !ok {
				return
			}
			// Unsubscribe wins over a simultaneously ready event.
			select {
			case <-sub.quit:
				return
			default:
			}
			b.deliver(sub, ev)
		}
	}
}

func (b *Bus) deliver(sub *subscriber, ev Event) {
	defer func() {
		if r := recover(); r != nil {
			b.reportPanic(sub.name, fmt.Sprintf("event handler for %q panicked: %v", ev.Kind, r))
		}
	}()
	sub.handler(b.ctx, ev)
}

func (b *Bus) reportPanic(source, message string) {
	if b.panicHook == nil {
		return
	}
	// A panicking hook must not defeat the boundary recovery.
	defer func() { _ = recover() }()
	b.panicHook(ErrorDetail{
		Code:     string(ErrCodeHandlerPanic),
		Severity: SeverityFatal,
		Message:  message,
		Source:   source,
	})
}

// Publish enqueues ev for every matching subscriber without blocking. A zero
// Timestamp is set to now. Publishing on a closed bus does nothing.
func (b *Bus) Publish(ev Event) {
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}

	var full []string
	b.mu.RLock()
	if !b.closed {
		for sub := range b.subs {
			if !slices.Contains(sub.kinds, ev.Kind) && !slices.Contains(sub.kinds, Wildcard) {
				continue
			}
			select {
			case sub.events <- ev:
			default:
				full = append(full, sub.name)
			}
		}
	}
	b.mu.RUnlock()

	for _, name := range full {
		b.recordDrop(name, ev)
	}
}

func (b *Bus) recordDrop(name string, ev Event) {
	b.dropMu.Lock()
	b.dropped[name]++
	total := b.dropped[name]
	b.dropMu.Unlock()

	if b.overflowHook != nil {
		defer func() { _ = recover() }()
		b.overflowHook(name, ev, total)
	}
}

// Dropped returns how many events were dropped for the subscriber name.
func (b *Bus) Dropped(subscriberName string) uint64 {
	b.dropMu.Lock()
	defer b.dropMu.Unlock()
	return b.dropped[subscriberName]
}

// RegisterCommand binds the single handler for name.
func (b *Bus) RegisterCommand(name string, handler CommandHandler) error {
	if name == "" || handler == nil {
		return wserror.New(ErrCodeInvalidCommand, "command name and handler are required", errorSource)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return wserror.New(ErrCodeClosed, "bus is closed", errorSource)
	}
	if _, ok := b.commands[name]; ok {
		return wserror.New(ErrCodeDuplicateCommand, "command already registered: "+name, errorSource)
	}
	b.commands[name] = handler
	return nil
}

// Dispatch runs the handler for cmd.Name on the calling goroutine. It fails fast
// if ctx is already done. A handler panic is returned as a HandlerPanic error.
func (b *Bus) Dispatch(ctx context.Context, cmd Command) (result any, err error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.RLock()
	handler, ok := b.commands[cmd.Name]
	closed := b.closed
	b.mu.RUnlock()

	if closed {
		return nil, wserror.New(ErrCodeClosed, "bus is closed", errorSource)
	}
	if !ok {
		return nil, wserror.New(ErrCodeUnknownCommand, "unknown command: "+cmd.Name, errorSource)
	}
	if cmd.Timestamp.IsZero() {
		cmd.Timestamp = time.Now().UTC()
	}

	defer func() {
		if r := recover(); r != nil {
			message := fmt.Sprintf("command %q panicked: %v", cmd.Name, r)
			b.reportPanic(errorSource, message)
			result, err = nil, wserror.New(ErrCodeHandlerPanic, message, errorSource)
		}
	}()
	return handler(ctx, cmd)
}

// Close stops accepting work, lets subscribers drain their queues and joins
// their goroutines. If ctx ends first, handler contexts are cancelled and the
// ctx error is returned. Close may be called again to finish joining.
func (b *Bus) Close(ctx context.Context) error {
	b.mu.Lock()
	if !b.closed {
		b.closed = true
		for sub := range b.subs {
			close(sub.events)
		}
		clear(b.subs)
	}
	b.mu.Unlock()

	done := make(chan struct{})
	go func() {
		b.wg.Wait()
		close(done)
	}()

	defer b.cancel()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("bus: close: %w", ctx.Err())
	}
}
