package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sumoward/learn-go/internal/health"
)

func TestRunOnceSanitizesTable(t *testing.T) {
	var out strings.Builder
	code, err := runOnce(&out, terminalTestTargets(), time.Second)
	if code != 0 || err != nil {
		t.Fatalf("runOnce = %d, %v; want 0, nil", code, err)
	}
	if text := out.String(); !strings.Contains(text, "local�probe") ||
		!strings.Contains(text, "1 up, 0 degraded, 0 down") || strings.ContainsAny(text, "\t\x1b") {
		t.Errorf("unexpected table output: %q", text)
	}
}

func TestRunOnceReturnsWriteError(t *testing.T) {
	code, err := runOnce(brokenOutput{}, terminalTestTargets(), time.Second)
	if code != 1 || !errors.Is(err, errBrokenOutput) {
		t.Fatalf("runOnce = %d, %v; want 1, %v", code, err, errBrokenOutput)
	}
}

func terminalTestTargets() []health.Target {
	return []health.Target{{Name: "local\x1bprobe", Kind: health.KindCommand, Address: "true"}}
}

var errBrokenOutput = errors.New("broken output")

type brokenOutput struct{}

func (brokenOutput) Write([]byte) (int, error) { return 0, errBrokenOutput }
