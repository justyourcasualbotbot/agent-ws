package tests

import (
	"errors"
	"fmt"
	"testing"

	wserror "github.com/ws-base-libs/ws-error-go"
)

type wsErrorMyCode string

type wsErrorOtherCode string

const wsErrorBoom wsErrorMyCode = "BOOM"

func TestWSErrorFormat(t *testing.T) {
	cause := errors.New("disk full")

	// Holding the results as error pins the exported return type at compile time.
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"new", wserror.New(wsErrorBoom, "failed", "store"), "store [BOOM]: failed"},
		{"new without message", wserror.New(wsErrorBoom, "", "store"), "store [BOOM]"},
		{"new without source", wserror.New(wsErrorBoom, "failed", ""), "[BOOM]: failed"},
		{"new without code", wserror.New(wsErrorMyCode(""), "failed", "store"), "store: failed"},
		{"new code only", wserror.New(wsErrorBoom, "", ""), "[BOOM]"},
		{"new empty", wserror.New(wsErrorMyCode(""), "", ""), "unknown error"},
		{"wrap", wserror.Wrap(wsErrorBoom, "failed", "store", cause), "store [BOOM]: failed: disk full"},
		{"wrap without message", wserror.Wrap(wsErrorBoom, "", "store", cause), "store [BOOM]: disk full"},
		{"wrap nil cause", wserror.Wrap(wsErrorBoom, "failed", "store", nil), "store [BOOM]: failed"},
		{"wrap cause only", wserror.Wrap(wsErrorMyCode(""), "", "", cause), "disk full"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err == nil {
				t.Fatal("got nil error")
			}
			var typed *wserror.Error[wsErrorMyCode]
			if !errors.As(tc.err, &typed) || typed == nil {
				t.Fatalf("got typed-nil or unexpected type %T", tc.err)
			}
			if got := tc.err.Error(); got != tc.want {
				t.Errorf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWSErrorAsConcrete(t *testing.T) {
	err := fmt.Errorf("outer: %w", wserror.New(wsErrorBoom, "failed", "store"))

	var typed *wserror.Error[wsErrorMyCode]
	if !errors.As(err, &typed) {
		t.Fatal("errors.As did not match *wserror.Error[wsErrorMyCode]")
	}
	if typed.Code != wsErrorBoom || typed.Message != "failed" || typed.Source != "store" || typed.Cause != nil {
		t.Errorf("unexpected fields: %+v", *typed)
	}

	var other *wserror.Error[wsErrorOtherCode]
	if errors.As(err, &other) {
		t.Error("errors.As matched *wserror.Error[wsErrorOtherCode]")
	}
}

func TestWSErrorAsCodedError(t *testing.T) {
	base := wserror.New(wsErrorBoom, "failed", "store")

	cases := map[string]error{
		"direct":         base,
		"wrapped":        fmt.Errorf("outer: %w", base),
		"double wrapped": fmt.Errorf("outermost: %w", fmt.Errorf("outer: %w", base)),
	}

	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			var coded wserror.CodedError
			if !errors.As(err, &coded) {
				t.Fatal("errors.As did not match wserror.CodedError")
			}
			if got := coded.ErrorCode(); got != "BOOM" {
				t.Errorf("ErrorCode() = %q, want %q", got, "BOOM")
			}
			if got := coded.ErrorMessage(); got != "failed" {
				t.Errorf("ErrorMessage() = %q, want %q", got, "failed")
			}
			if got := coded.ErrorSource(); got != "store" {
				t.Errorf("ErrorSource() = %q, want %q", got, "store")
			}
		})
	}
}

func TestWSErrorIsThroughCause(t *testing.T) {
	sentinel := errors.New("sentinel")
	wrapped := wserror.Wrap(wsErrorBoom, "failed", "store", sentinel)
	nested := wserror.Wrap(wsErrorOtherCode("OTHER"), "retry", "service", wrapped)

	for name, err := range map[string]error{
		"wrap":   wrapped,
		"nested": nested,
		"fmt":    fmt.Errorf("outer: %w", nested),
	} {
		if !errors.Is(err, sentinel) {
			t.Errorf("%s: errors.Is did not reach the cause", name)
		}
	}

	if errors.Is(wserror.New(wsErrorBoom, "failed", "store"), sentinel) {
		t.Error("errors.Is matched an error without a cause")
	}
}

func TestWSErrorNilReceiver(t *testing.T) {
	var e *wserror.Error[wsErrorMyCode]

	if got := e.Error(); got != "<nil>" {
		t.Errorf("Error() = %q, want %q", got, "<nil>")
	}
	if got := e.Unwrap(); got != nil {
		t.Errorf("Unwrap() = %v, want nil", got)
	}
	if code, msg, src := e.ErrorCode(), e.ErrorMessage(), e.ErrorSource(); code != "" || msg != "" || src != "" {
		t.Errorf("accessors = %q, %q, %q, want empty", code, msg, src)
	}
}
