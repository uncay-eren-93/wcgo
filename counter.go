package main

import (
	"bufio"
	"io"
	"regexp"
	"sort"
	"strings"
)

// tokenPattern matches runs of ASCII letters and keeps a single internal
// apostrophe, so contractions such as "don't" survive tokenization.
var tokenPattern = regexp.MustCompile(`[A-Za-z]+(?:'[A-Za-z]+)?`)

// Entry pairs a normalized word with the number of times it was observed.
type Entry struct {
	Word  string
	Count int
}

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

// FilterMin returns a copy holding only words seen at least min times. The
// receiver is left untouched so callers can still report the full total.
func (c Counts) FilterMin(min int) Counts {
	filtered := make(Counts)
	for word, count := range c {
		if count >= min {
			filtered[word] = count
		}
	}
	return filtered
}

// Top returns the highest ranked words. Ranking is by descending count, then
// by ascending word, so ties are stable across runs. A negative limit returns
// an empty slice; a limit of zero returns every word.
func (c Counts) Top(limit int) []Entry {
	entries := make([]Entry, 0, len(c))
	for word, count := range c {
		entries = append(entries, Entry{Word: word, Count: count})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Count != entries[j].Count {
			return entries[i].Count > entries[j].Count
		}
		return entries[i].Word < entries[j].Word
	})
	if limit < 0 {
		return nil
	}
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	return entries
}
