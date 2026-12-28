package main

import (
	_ "embed"
	"errors"
	"strings"
)

// The speedup for parts with many stacked overhangs, kept as a patch so that it
// also applies to versions downloaded later.
//
//go:embed fill-speedup.patch
var fillPatch string

const patchedFile = "fins/fill.js"

// applyPatch applies a one-file unified diff. Each hunk must match in exactly one
// place, or nothing is applied: upstream's own file is always a correct fallback.
func applyPatch(src, diff string) (string, error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	diff = strings.ReplaceAll(diff, "\r\n", "\n")
	var from, to strings.Builder
	hunks := 0
	flush := func() error {
		if from.Len() == 0 {
			return nil
		}
		if strings.Count(src, from.String()) != 1 {
			return errors.New("the file has changed")
		}
		src = strings.Replace(src, from.String(), to.String(), 1)
		from.Reset()
		to.Reset()
		hunks++
		return nil
	}
	in := false
	for _, line := range strings.SplitAfter(diff, "\n") {
		if strings.HasPrefix(line, "@@") {
			if err := flush(); err != nil {
				return "", err
			}
			in = true
			continue
		}
		if !in || line == "" {
			continue
		}
		switch line[0] {
		case ' ':
			from.WriteString(line[1:])
			to.WriteString(line[1:])
		case '-':
			from.WriteString(line[1:])
		case '+':
			to.WriteString(line[1:])
		}
	}
	if err := flush(); err != nil {
		return "", err
	}
	if hunks == 0 {
		return "", errors.New("empty patch")
	}
	return src, nil
}
