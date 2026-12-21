package logger

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestInit_ProductionLogsToStdout(t *testing.T) {
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tmpDir := t.TempDir()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer func() {
		_ = os.Chdir(origWD)
	}()

	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w

	Init("production")
	Info("render stdout check")

	_ = w.Close()
	os.Stdout = origStdout

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	_ = r.Close()

	if !strings.Contains(buf.String(), "render stdout check") {
		t.Fatalf("expected production logs to stream to stdout, got %q", buf.String())
	}
}
