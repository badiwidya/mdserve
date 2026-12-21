package main

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
)

// Goldmark's default heading IDs discard non-ASCII characters.
type headingIDs map[string]int

func (ids headingIDs) Put(value []byte) {
	ids[string(value)] = 1
}

func (ids headingIDs) Generate(value []byte, _ ast.NodeKind) []byte {
	var slug strings.Builder
	for _, r := range strings.TrimSpace(string(value)) {
		switch {
		case unicode.IsSpace(r):
			slug.WriteByte('-')
		case unicode.IsLetter(r), unicode.IsNumber(r), unicode.IsMark(r), r == '-', r == '_':
			slug.WriteRune(unicode.ToLower(r))
		}
	}

	base := slug.String()
	if base == "" {
		base = "heading"
	}
	if next := ids[base]; next > 0 {
		for {
			id := base + "-" + strconv.Itoa(next)
			next++
			if ids[id] == 0 {
				ids[base] = next
				ids[id] = 1
				return []byte(id)
			}
		}
	}
	ids[base] = 1
	return []byte(base)
}
