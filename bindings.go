package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type binding struct {
	keys      string
	command   string
	readCell  bool
	writeCell bool
}

// parseBindings parses bindings.
func parseBindings(r io.Reader) ([]binding, error) {
	var bindings []binding

	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, math.MaxInt)
	for n := 1; scanner.Scan(); n++ {
		line := scanner.Text()

		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}

		keys, command, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("line %d: missing ':'", n)
		}

		keys, readCell := strings.CutPrefix(keys, "<")
		keys, writeCell := strings.CutPrefix(keys, ">")
		if keys == "" {
			return nil, fmt.Errorf("line %d: empty key sequence", n)
		}
		if !utf8.ValidString(keys) {
			return nil, fmt.Errorf("line %d: invalid UTF-8 in key sequence", n)
		}
		for _, ch := range keys {
			if !unicode.IsPrint(ch) || unicode.IsSpace(ch) || strings.ContainsRune("#<>", ch) {
				return nil, fmt.Errorf("line %d: invalid key sequence %q", n, keys)
			}
		}

		bindings = append(bindings, binding{
			keys:      keys,
			command:   command,
			readCell:  readCell,
			writeCell: writeCell,
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read bindings: %w", err)
	}

	// In lexical order, a prefix conflicts with its immediate successor.
	slices.SortFunc(bindings, func(a, b binding) int {
		return strings.Compare(a.keys, b.keys)
	})
	for i := 1; i < len(bindings); i++ {
		prev, keys := bindings[i-1].keys, bindings[i].keys
		if prev == keys {
			return nil, fmt.Errorf("duplicate key sequence %q", keys)
		}
		if strings.HasPrefix(keys, prev) {
			return nil, fmt.Errorf("key sequence %q is a prefix of %q", prev, keys)
		}
	}
	return bindings, nil
}
