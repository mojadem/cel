package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
)

type executor struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

// execute runs the command and returns the next cell.
// A failed or interrupted command leaves the cell unchanged
// and is not a session error.
func (e executor) execute(b binding, cell []byte) ([]byte, error) {
	shell, ok := os.LookupEnv("SHELL")
	if !ok {
		shell = "/bin/sh"
	}

	cmd := exec.Command(shell, "-c", b.command)
	cmd.Stdin = e.stdin
	cmd.Stdout = e.stdout
	cmd.Stderr = e.stderr

	var output bytes.Buffer
	if b.readCell {
		cmd.Stdin = bytes.NewReader(cell)
	}
	if b.writeCell {
		cmd.Stdout = &output
	}

	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			return cell, nil
		}
		return cell, err
	}
	if b.writeCell {
		return output.Bytes(), nil
	}
	return cell, nil
}
