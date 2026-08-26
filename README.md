# wcgo

`wcgo` counts word frequencies in a text file and prints the most
common words. Tokens are lowercased, and an internal apostrophe is kept so
`don't` stays one token. It builds against the Go standard library only.

## Quick start

```sh
go build -o wcgo .
./wcgo testdata/ssh_config.txt --top 5
```

Input, from `testdata/ssh_config.txt`:

```
# Sample OpenSSH client configuration used by the tests.

Host bastion
    HostName bastion.internal
    User deploy
    ForwardAgent no

Host bastion
    User deploy

Host internal
    HostName bastion.internal
    User deploy
    Port 2222
```

Output:

```
     4  bastion
     3  deploy
     3  host
     3  user
     2  hostname
```

Rows are ordered by descending count, then by ascending word, so repeated runs
on the same file produce identical output.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--top N` | `10` | Print at most N rows; `0` prints every observed word. |
| `--min-count N` | `1` | Drop words seen fewer than N times before ranking. |
| `-h`, `--help` | | Print usage and exit with status 0. |

Flags may appear before or after the file path; both `--top 5` and `--top=5`
are accepted. A second positional argument is rejected.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Ranking printed, including `--help`. |
| `1` | The input file could not be opened or read. |
| `2` | Usage error: unknown flag, missing file, or an out-of-range value. |

The summary line (`N unique words, M total`) goes to standard error, so
standard output stays clean when piped into another tool.

## Tests

```sh
go test ./...
go vet ./...
```

The suite is table-driven and covers tokenization edge cases, ranking ties,
`--min-count` filtering, and the exit codes above.

Source: https://github.com/uncay-eren-93/wcgo
