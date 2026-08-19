package main

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

// tokenPattern matches runs of ASCII letters and keeps a single internal
// apostrophe, so contractions such as "don't" survive tokenization.
var tokenPattern = regexp.MustCompile(`[A-Za-z]+(?:'[A-Za-z]+)?`)

// Counts maps a normalized word to its frequency.
type Counts map[string]int

// Tokenize lowercases text and splits it into word tokens. Digits and
// punctuation act as separators and are never part of a token.
func Tokenize(text string) []string {
	matches := tokenPattern.FindAllString(text, -1)
	tokens := make([]string, 0, len(matches))
	for _, match := range matches {
		tokens = append(tokens, strings.ToLower(match))
	}
	return tokens
}

// CountReader consumes r line by line and accumulates word frequencies. Lines
// longer than one megabyte are rejected by the underlying scanner.
func CountReader(r io.Reader) (Counts, error) {
	counts := make(Counts)
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		for _, token := range Tokenize(scanner.Text()) {
			counts[token]++
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}

// Total returns the number of tokens counted, including repeats.
func (c Counts) Total() int {
	total := 0
	for _, count := range c {
		total += count
	}
	return total
}
