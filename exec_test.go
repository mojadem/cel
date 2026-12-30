package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestExecute(t *testing.T) {
	t.Setenv("SHELL", "/bin/sh")

	tests := []struct {
		name       string
		binding    binding
		stdin      string
		cell       string
		wantCell   string
		wantStdout string
		wantStderr string
	}{
		{
			name:       "routes stdin to stdout without changing the cell",
			binding:    binding{command: "cat"},
			stdin:      "bar",
			cell:       "foo",
			wantCell:   "foo",
			wantStdout: "bar",
		},
		{
			name:       "reads the cell without changing it",
			binding:    binding{command: "cat", readCell: true},
			cell:       "foo",
			wantCell:   "foo",
			wantStdout: "foo",
		},
		{
			name:     "replaces the cell with output from stdin",
			binding:  binding{command: "cat", writeCell: true},
			stdin:    "bar",
			cell:     "foo",
			wantCell: "bar",
		},
		{
			name:     "reads and replaces the cell while preserving arbitrary bytes",
			binding:  binding{command: "printf baz; cat", readCell: true, writeCell: true},
			cell:     "\x00\xfffoo\n",
			wantCell: "baz\x00\xfffoo\n",
		},
		{
			name:       "keeps stderr separate from cell output",
			binding:    binding{command: "printf foo; printf baz >&2", writeCell: true},
			wantCell:   "foo",
			wantStderr: "baz",
		},
		{
			name:     "clears the cell on successful empty output",
			binding:  binding{command: "true", writeCell: true},
			cell:     "foo",
			wantCell: "",
		},
		{
			name:     "discards output on failure",
			binding:  binding{command: "printf baz; exit 1", writeCell: true},
			cell:     "foo",
			wantCell: "foo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			e := executor{
				stdin:  strings.NewReader(tt.stdin),
				stdout: &stdout,
				stderr: &stderr,
			}

			cell, err := e.execute(tt.binding, []byte(tt.cell))

			if err != nil {
				t.Fatal(err)
			}
			if string(cell) != tt.wantCell {
				t.Errorf("cell = %q, want %q", cell, tt.wantCell)
			}
			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tt.wantStdout)
			}
			if got := stderr.String(); got != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", got, tt.wantStderr)
			}
		})
	}
}

func TestExecuteDefaultShell(t *testing.T) {
	t.Setenv("SHELL", "")
	if err := os.Unsetenv("SHELL"); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	e := executor{stdin: strings.NewReader(""), stdout: &stdout, stderr: io.Discard}

	if _, err := e.execute(binding{command: `printf %s "$0"`}, nil); err != nil {
		t.Fatal(err)
	}
	if got := stdout.String(); got != "/bin/sh" {
		t.Errorf("shell = %q, want /bin/sh", got)
	}
}

func TestExecuteMissingShell(t *testing.T) {
	t.Setenv("SHELL", t.TempDir()+"/missing")
	e := executor{stdin: strings.NewReader(""), stdout: io.Discard, stderr: io.Discard}

	if _, err := e.execute(binding{command: "true"}, nil); err == nil {
		t.Error("expected an error starting the configured shell")
	}
}
