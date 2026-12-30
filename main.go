package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"unicode"

	"golang.org/x/term"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "cel:", err)
		os.Exit(1)
	}
}

func run() (err error) {
	bindings, err := parseBindings(os.Stdin)
	if err != nil {
		return err
	}

	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer tty.Close()

	// Catch SIGINT so child processes don't inherit an ignored signal.
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer signal.Stop(interrupts)

	fd := int(tty.Fd())
	initialState, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, term.Restore(fd, initialState))
	}()

	// Prevent ReadRune from buffering input intended for the next command.
	input := bufio.NewReader(singleByteReader{tty})
	e := executor{stdin: tty, stdout: os.Stdout, stderr: os.Stderr}
	var cell []byte

	for {
		if _, err := tty.WriteString("cel> "); err != nil {
			return err
		}

		var keys string
		for {
			key, _, err := input.ReadRune()
			if err != nil {
				return err
			}

			if key == '\x03' { // Ctrl-C
				if _, err := tty.WriteString("^C"); err != nil {
					return err
				}
				break
			}
			if key == '\x04' { // Ctrl-D
				_, err = tty.WriteString("\r\n")
				return err
			}

			if unicode.IsPrint(key) {
				if _, err := tty.WriteString(string(key)); err != nil {
					return err
				}
			}
			keys += string(key)
			b, kind := match(bindings, keys)
			if kind == matchPrefix {
				continue
			}
			if kind == matchMiss {
				break
			}

			if _, err := fmt.Fprintf(tty, ": %s\r\n", strings.TrimLeft(b.command, " \t")); err != nil {
				return err
			}
			if err := term.Restore(fd, initialState); err != nil {
				return err
			}
			cell, err = e.execute(b, cell)
			if err != nil {
				return err
			}
			if _, err := term.MakeRaw(fd); err != nil {
				return err
			}
			break
		}

		if _, err := tty.WriteString("\r\n"); err != nil {
			return err
		}
	}
}

type singleByteReader struct {
	io.Reader
}

func (r singleByteReader) Read(p []byte) (int, error) {
	return r.Reader.Read(p[:min(len(p), 1)])
}
