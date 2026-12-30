package main

import "strings"

type matchKind int

const (
	matchMiss matchKind = iota
	matchPrefix
	matchExact
)

func match(bindings []binding, input string) (binding, matchKind) {
	for _, b := range bindings {
		if b.keys == input {
			return b, matchExact
		}
		if strings.HasPrefix(b.keys, input) {
			return binding{}, matchPrefix
		}
	}
	return binding{}, matchMiss
}
