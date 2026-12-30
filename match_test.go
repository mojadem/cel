package main

import "testing"

func TestMatch(t *testing.T) {
	a := binding{keys: "a", command: "foo"}
	bc := binding{keys: "bc", command: "bar", readCell: true}
	bd := binding{keys: "bd", command: "baz", writeCell: true}
	bindings := []binding{bc, a, bd}

	tests := []struct {
		name     string
		input    string
		wantKind matchKind
		want     binding
	}{
		{
			name:     "matches a single key",
			input:    "a",
			wantKind: matchExact,
			want:     a,
		},
		{
			name:     "recognizes a shared prefix",
			input:    "b",
			wantKind: matchPrefix,
		},
		{
			name:     "matches the first sequence with a shared prefix",
			input:    "bc",
			wantKind: matchExact,
			want:     bc,
		},
		{
			name:     "matches the second sequence with a shared prefix",
			input:    "bd",
			wantKind: matchExact,
			want:     bd,
		},
		{
			name:     "misses after a valid prefix",
			input:    "be",
			wantKind: matchMiss,
		},
		{
			name:     "misses an unbound key",
			input:    "x",
			wantKind: matchMiss,
		},
		{
			name:     "distinguishes case",
			input:    "A",
			wantKind: matchMiss,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, kind := match(bindings, tt.input)
			if kind != tt.wantKind {
				t.Fatalf("got match kind %v, want %v", kind, tt.wantKind)
			}
			if kind == matchExact && got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
