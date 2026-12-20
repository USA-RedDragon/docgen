//go:build unix

package proc

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestLimitStopsACommand(t *testing.T) {
	t.Parallel()
	ctx, cancel := WithLimit(t.Context(), 200*time.Millisecond)
	defer cancel()
	_, _, err := Run(ctx, t.TempDir(), nil, "sh", "-c", "sleep 60")
	var limit *LimitError
	if !errors.As(err, &limit) || limit.Limit != 200*time.Millisecond {
		t.Fatalf("err %v, want a LimitError of 200ms", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err %v does not wrap DeadlineExceeded", err)
	}
	want := "stopped after the 200ms timeout; raise timeout in .docgen.yaml or with -timeout (0 for no limit)"
	if err.Error() != want {
		t.Errorf("err %q, want %q", err, want)
	}
}

func TestLimitStopsACombinedCommand(t *testing.T) {
	t.Parallel()
	ctx, cancel := WithLimit(t.Context(), 200*time.Millisecond)
	defer cancel()
	_, err := RunCombined(ctx, t.TempDir(), nil, "sh", "-c", "sleep 60")
	var limit *LimitError
	if !errors.As(err, &limit) {
		t.Fatalf("err %v, want a LimitError", err)
	}
}

func TestNoLimitCompletes(t *testing.T) {
	t.Parallel()
	for _, limit := range []time.Duration{0, -time.Second} {
		ctx, cancel := WithLimit(t.Context(), limit)
		out, _, err := Run(ctx, t.TempDir(), nil, "sh", "-c", "sleep 0.5; echo done")
		cancel()
		if err != nil || out != "done\n" {
			t.Errorf("limit %v: out %q, err %v", limit, out, err)
		}
	}
}

func TestLongLimitCompletes(t *testing.T) {
	t.Parallel()
	ctx, cancel := WithLimit(t.Context(), time.Minute)
	defer cancel()
	out, _, err := Run(ctx, t.TempDir(), nil, "sh", "-c", "echo done")
	if err != nil || out != "done\n" {
		t.Errorf("out %q, err %v", out, err)
	}
}

func TestInterruptIsNotALimit(t *testing.T) {
	t.Parallel()
	parent, interrupt := context.WithCancel(t.Context())
	defer interrupt()
	ctx, cancel := WithLimit(parent, time.Hour)
	defer cancel()
	time.AfterFunc(300*time.Millisecond, interrupt)
	_, _, err := Run(ctx, t.TempDir(), nil, "sh", "-c", "sleep 60")
	var limit *LimitError
	if err == nil || errors.As(err, &limit) || strings.Contains(err.Error(), "timeout") {
		t.Fatalf("err %v, want an interrupt that is not a LimitError", err)
	}
	if !strings.Contains(err.Error(), "signal: interrupt") {
		t.Errorf("err %v, want the signal text of an interrupt", err)
	}
}

func TestInnerLimitNamesItself(t *testing.T) {
	t.Parallel()
	outer, cancelOuter := WithLimit(t.Context(), time.Hour)
	defer cancelOuter()
	inner, cancelInner := WithLimit(outer, 200*time.Millisecond)
	defer cancelInner()
	_, _, err := Run(inner, t.TempDir(), nil, "sh", "-c", "sleep 60")
	var limit *LimitError
	if !errors.As(err, &limit) || limit.Limit != 200*time.Millisecond {
		t.Fatalf("err %v, want a LimitError of 200ms", err)
	}
}
