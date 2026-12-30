package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestParseBindings(t *testing.T) {
	tests := []struct {
		name    string
		inputs  []string
		want    []binding
		wantErr bool
	}{
		{
			name:   "accepts one binding per line",
			inputs: []string{"a:foo\nbc:bar\nbd:baz"},
			want: []binding{
				{keys: "a", command: "foo"},
				{keys: "bc", command: "bar"},
				{keys: "bd", command: "baz"},
			},
		},
		{
			name:   "accepts all redirection prefixes",
			inputs: []string{"<a:foo\n>b:bar\n<>c:baz"},
			want: []binding{
				{keys: "a", command: "foo", readCell: true},
				{keys: "b", command: "bar", writeCell: true},
				{keys: "c", command: "baz", readCell: true, writeCell: true},
			},
		},
		{
			name:   "accepts printable Unicode in key sequences",
			inputs: []string{"éλ日:foo"},
			want: []binding{
				{keys: "éλ日", command: "foo"},
			},
		},
		{
			name:   "accepts case-sensitive key sequences",
			inputs: []string{"a:foo\nA:bar"},
			want: []binding{
				{keys: "a", command: "foo"},
				{keys: "A", command: "bar"},
			},
		},
		{
			name:   "preserves commands verbatim after the first colon",
			inputs: []string{"a:  foo:bar  "},
			want: []binding{
				{keys: "a", command: "  foo:bar  "},
			},
		},
		{
			name:   "ignores blank lines and comments",
			inputs: []string{"a:foo\n\n# comment\nb:bar"},
			want: []binding{
				{keys: "a", command: "foo"},
				{keys: "b", command: "bar"},
			},
		},
		{
			name:    "rejects missing separator",
			inputs:  []string{"foo"},
			wantErr: true,
		},
		{
			name:    "rejects empty key sequences",
			inputs:  []string{":foo"},
			wantErr: true,
		},
		{
			name:    "rejects whitespace in key sequences",
			inputs:  []string{" a:foo", "a\u00a0b:foo"},
			wantErr: true,
		},
		{
			name:    "rejects non-printable characters in key sequences",
			inputs:  []string{"\x1b:foo", "\u200b:foo"},
			wantErr: true,
		},
		{
			name:    "rejects invalid UTF-8 in key sequences",
			inputs:  []string{"\xff:foo"},
			wantErr: true,
		},
		{
			name:    "rejects reserved characters in key sequences",
			inputs:  []string{"a#b:foo", "a<b:foo", "a>b:foo"},
			wantErr: true,
		},
		{
			name:    "rejects invalid redirection prefixes",
			inputs:  []string{"<<a:foo", ">>a:foo", "><a:foo"},
			wantErr: true,
		},
		{
			name:    "rejects duplicate key sequences",
			inputs:  []string{"a:foo\n>a:bar"},
			wantErr: true,
		},
		{
			name:    "rejects a key sequence that is a prefix of another",
			inputs:  []string{"a:foo\nab:bar", "aa:bar\na:foo"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, input := range tt.inputs {
				got, err := parseBindings(strings.NewReader(input))

				if tt.wantErr {
					if err == nil {
						t.Errorf("expected error for %q", input)
					}
					continue
				}
				if err != nil {
					t.Fatalf("%q: %v", input, err)
				}
				if len(got) != len(tt.want) {
					t.Fatalf("got %d bindings, want %d", len(got), len(tt.want))
				}
				for _, b := range tt.want {
					if !slices.Contains(got, b) {
						t.Errorf("missing %#v in %#v", b, got)
					}
				}
			}
		})
	}
}

func TestParseBindingsReadError(t *testing.T) {
	if _, err := parseBindings(iotest.ErrReader(errors.New("read error"))); err == nil {
		t.Error("expected a read error")
	}
}
