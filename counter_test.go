package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{name: "empty", in: "", want: nil},
		{name: "lowercases", in: "Host Bastion", want: []string{"host", "bastion"}},
		{name: "keeps apostrophe", in: "don't stop", want: []string{"don't", "stop"}},
		{name: "splits on digits", in: "Port 2222 id_ed25519", want: []string{"port", "id", "ed"}},
		{name: "drops punctuation", in: "user=deploy;host,", want: []string{"user", "deploy", "host"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Tokenize(tt.in)
			if len(got) != len(tt.want) {
				t.Fatalf("Tokenize(%q) = %v, want %v", tt.in, got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("Tokenize(%q)[%d] = %q, want %q", tt.in, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestCountReader(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want Counts
	}{
		{name: "empty", in: "", want: Counts{}},
		{name: "folds case", in: "Host bastion\nhost BASTION\n", want: Counts{"host": 2, "bastion": 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CountReader(strings.NewReader(tt.in))
			if err != nil {
				t.Fatalf("CountReader(%q) error: %v", tt.in, err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("CountReader(%q) = %v, want %v", tt.in, got, tt.want)
			}
			for word, count := range tt.want {
				if got[word] != count {
					t.Fatalf("CountReader(%q)[%q] = %d, want %d", tt.in, word, got[word], count)
				}
			}
		})
	}
}

func TestTop(t *testing.T) {
	counts := Counts{"host": 3, "user": 3, "deploy": 2, "bastion": 4}
	tests := []struct {
		name  string
		limit int
		want  []string
	}{
		{name: "ranks by count then word", limit: 10, want: []string{"bastion", "host", "user", "deploy"}},
		{name: "truncates", limit: 2, want: []string{"bastion", "host"}},
		{name: "zero keeps all", limit: 0, want: []string{"bastion", "host", "user", "deploy"}},
		{name: "negative returns nothing", limit: -1, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := counts.Top(tt.limit)
			if len(got) != len(tt.want) {
				t.Fatalf("Top(%d) = %v, want %v", tt.limit, got, tt.want)
			}
			for i := range got {
				if got[i].Word != tt.want[i] {
					t.Fatalf("Top(%d)[%d] = %q, want %q", tt.limit, i, got[i].Word, tt.want[i])
				}
			}
		})
	}
}

func TestFilterMin(t *testing.T) {
	counts := Counts{"host": 3, "user": 2, "port": 1}
	got := counts.FilterMin(2)
	if len(got) != 2 || got["host"] != 3 || got["user"] != 2 {
		t.Fatalf("FilterMin(2) = %v", got)
	}
	if len(counts) != 3 {
		t.Fatalf("FilterMin mutated the receiver: %v", counts)
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    options
		wantErr bool
	}{
		{name: "defaults", args: []string{"file.txt"}, want: options{path: "file.txt", top: 10, minCount: 1}},
		{name: "flag after path", args: []string{"file.txt", "--top", "5"}, want: options{path: "file.txt", top: 5, minCount: 1}},
		{name: "equals form", args: []string{"--top=3", "--min-count=2", "file.txt"}, want: options{path: "file.txt", top: 3, minCount: 2}},
		{name: "help", args: []string{"--help"}, wantErr: true},
		{name: "missing file", args: []string{"--top", "2"}, wantErr: true},
		{name: "negative top", args: []string{"file.txt", "--top", "-2"}, wantErr: true},
		{name: "unknown flag", args: []string{"--bogus", "file.txt"}, wantErr: true},
		{name: "two paths", args: []string{"a.txt", "b.txt"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseArgs(%v) error = nil, want error", tt.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs(%v) error: %v", tt.args, err)
			}
			if got != tt.want {
				t.Fatalf("parseArgs(%v) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	content := "Host bastion\n    User deploy\nHost bastion\n    User deploy\nPort 2222\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write sample: %v", err)
	}
	var stdout, stderr strings.Builder
	code := run([]string{path, "--top", "2"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit = %d, stderr = %q", code, stderr.String())
	}
	wantOut := "     2  bastion\n     2  deploy\n"
	if stdout.String() != wantOut {
		t.Fatalf("stdout = %q, want %q", stdout.String(), wantOut)
	}
	if !strings.Contains(stderr.String(), "5 unique words, 9 total") {
		t.Fatalf("stderr = %q, want summary line", stderr.String())
	}
}

func TestRunExitCodes(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name string
		args []string
		want int
	}{
		{name: "missing file", args: []string{filepath.Join(dir, "absent.txt")}, want: 1},
		{name: "unknown flag", args: []string{"--bogus"}, want: 2},
		{name: "help", args: []string{"--help"}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			if got := run(tt.args, &stdout, &stderr); got != tt.want {
				t.Fatalf("run(%v) exit = %d, want %d", tt.args, got, tt.want)
			}
		})
	}
}
