package gocmd

import (
	"testing"
	"time"
)

func TestLimitsOfTheDefaultTimeout(t *testing.T) {
	t.Parallel()
	if DefaultTimeout != 10*time.Minute {
		t.Errorf("DefaultTimeout %v", DefaultTimeout)
	}
	if got := ToolLimit(DefaultTimeout); got != 5*time.Minute {
		t.Errorf("ToolLimit %v, want 5m", got)
	}
	if got := RecordLimit(DefaultTimeout); got != 20*time.Minute {
		t.Errorf("RecordLimit %v, want 20m", got)
	}
}

func TestZeroTimeoutSetsNoLimit(t *testing.T) {
	t.Parallel()
	if ToolLimit(0) != 0 || RecordLimit(0) != 0 {
		t.Errorf("ToolLimit %v, RecordLimit %v", ToolLimit(0), RecordLimit(0))
	}
	s := &Session{}
	ctx, cancel := s.WithLimit(t.Context())
	defer cancel()
	if _, ok := ctx.Deadline(); ok {
		t.Error("a deadline with no timeout")
	}
}

func TestSessionLimits(t *testing.T) {
	t.Parallel()
	s := &Session{Timeout: 10 * time.Minute}
	n := s.Nested()
	if n.Timeout != s.Timeout {
		t.Errorf("Nested timeout %v", n.Timeout)
	}
	for name, c := range map[string]struct {
		with func() (time.Time, bool)
		want time.Duration
	}{
		"limit": {func() (time.Time, bool) {
			ctx, cancel := s.WithLimit(t.Context())
			defer cancel()
			return ctx.Deadline()
		}, 10 * time.Minute},
		"tool": {func() (time.Time, bool) {
			ctx, cancel := s.WithToolLimit(t.Context())
			defer cancel()
			return ctx.Deadline()
		}, 5 * time.Minute},
		"record": {func() (time.Time, bool) {
			ctx, cancel := s.WithRecordLimit(t.Context())
			defer cancel()
			return ctx.Deadline()
		}, 20 * time.Minute},
	} {
		start := time.Now()
		d, ok := c.with()
		if !ok {
			t.Errorf("%s: no deadline", name)
			continue
		}
		if got := d.Sub(start); got < c.want-time.Second || got > c.want+time.Second {
			t.Errorf("%s: deadline in %v, want %v", name, got, c.want)
		}
	}
}
