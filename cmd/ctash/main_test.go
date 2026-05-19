package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCreateRejectsPipedMultilineCommand(t *testing.T) {
	t.Setenv("CTASH_CONFIG_DIR", t.TempDir())
	var stdout, stderr bytes.Buffer
	err := run([]string{"create"}, strings.NewReader("bad\nprintf 'one\ntwo'\n"), &stdout, &stderr)
	if err == nil || err.Error() != "cmd must be a single line" {
		t.Fatalf("run create error = %v, want cmd must be a single line", err)
	}
}

func TestCreatePipedSingleLineCommand(t *testing.T) {
	t.Setenv("CTASH_CONFIG_DIR", t.TempDir())
	var stdout, stderr bytes.Buffer
	err := run([]string{"create"}, strings.NewReader("dev\nprintf dev\n"), &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "Run it with: ctash apply dev") {
		t.Fatalf("unexpected stdout: %s", stdout.String())
	}
}
