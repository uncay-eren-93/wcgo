package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usage = `usage: wcgo FILE [--top N] [--min-count N]

Count word frequencies in FILE and print the highest ranked words.

  --top N        print at most N rows (default 10, 0 prints every word)
  --min-count N  drop words seen fewer than N times (default 1)
  -h, --help     print this message and exit
`

var errHelp = errors.New("help requested")

type options struct {
	path     string
	top      int
	minCount int
}

func parseArgs(args []string) (options, error) {
	opts := options{top: 10, minCount: 1}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return opts, errHelp
		case arg == "--top" || arg == "-top":
			i++
			if i >= len(args) {
				return opts, errors.New("--top requires a value")
			}
			value, err := strconv.Atoi(args[i])
			if err != nil {
				return opts, fmt.Errorf("--top: %q is not a number", args[i])
			}
			opts.top = value
		case strings.HasPrefix(arg, "--top="):
			raw := strings.TrimPrefix(arg, "--top=")
			value, err := strconv.Atoi(raw)
			if err != nil {
				return opts, fmt.Errorf("--top: %q is not a number", raw)
			}
			opts.top = value
		case arg == "--min-count" || arg == "-min-count":
			i++
			if i >= len(args) {
				return opts, errors.New("--min-count requires a value")
			}
			value, err := strconv.Atoi(args[i])
			if err != nil {
				return opts, fmt.Errorf("--min-count: %q is not a number", args[i])
			}
			opts.minCount = value
		case strings.HasPrefix(arg, "--min-count="):
			raw := strings.TrimPrefix(arg, "--min-count=")
			value, err := strconv.Atoi(raw)
			if err != nil {
				return opts, fmt.Errorf("--min-count: %q is not a number", raw)
			}
			opts.minCount = value
		case strings.HasPrefix(arg, "-") && arg != "-":
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			if opts.path != "" {
				return opts, fmt.Errorf("unexpected argument %q", arg)
			}
			opts.path = arg
		}
	}
	if opts.path == "" {
		return opts, errors.New("missing input file")
	}
	if opts.top < 0 {
		return opts, errors.New("--top must be zero or greater")
	}
	if opts.minCount < 1 {
		return opts, errors.New("--min-count must be one or greater")
	}
	return opts, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		if errors.Is(err, errHelp) {
			fmt.Fprint(stdout, usage)
			return 0
		}
		fmt.Fprintf(stderr, "wcgo: %v\n\n", err)
		fmt.Fprint(stderr, usage)
		return 2
	}
	file, err := os.Open(opts.path)
	if err != nil {
		fmt.Fprintf(stderr, "wcgo: %v\n", err)
		return 1
	}
	defer file.Close()
	counts, err := CountReader(file)
	if err != nil {
		fmt.Fprintf(stderr, "wcgo: read %s: %v\n", opts.path, err)
		return 1
	}
	ranked := counts.FilterMin(opts.minCount)
	for _, entry := range ranked.Top(opts.top) {
		fmt.Fprintf(stdout, "%6d  %s\n", entry.Count, entry.Word)
	}
	fmt.Fprintf(stderr, "%d unique words, %d total\n", len(ranked), counts.Total())
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
