# Deepsearch-mockgen-cli

This is a simple tool to generate mocks for Go interfaces. It uses the `mockgen` tool from the `[github.com/golang/mock](https://github.com/uber-go/mock)` package.

## Installation

### Option 1: `go install`

```bash
go install github.com/FournyP/deepsearch-mockgen-cli@latest
```

This installs the latest tagged release into `$GOPATH/bin` (or `$HOME/go/bin`). Make sure that directory is on your `PATH`.

### Option 2: Prebuilt binaries

Prebuilt binaries for Linux, macOS, and Windows (both `amd64` and `arm64`) are attached to every [GitHub release](https://github.com/FournyP/deepsearch-mockgen-cli/releases).

Download the archive matching your platform, extract it, and move the `deepsearch-mockgen-cli` binary somewhere on your `PATH`:

```bash
# Example for Linux amd64
curl -L -o deepsearch-mockgen-cli.tar.gz \
  https://github.com/FournyP/deepsearch-mockgen-cli/releases/latest/download/deepsearch-mockgen-cli_<version>_linux_x86_64.tar.gz
tar -xzf deepsearch-mockgen-cli.tar.gz
mv deepsearch-mockgen-cli /usr/local/bin/
```

On Windows, download the `.zip` archive instead and extract the `.exe`.

### Option 3: Build from source

```bash
go build .
mv deepsearch-mockgen-cli $GOPATH/bin
```

## Usage

```bash
deepsearch-mockgen-cli
```

Options:

```
-S, --search <dir>       Directory to search for interfaces
-O, --output <dir>       Directory to save generated mocks
-A, --all                Generate mocks for all interfaces without prompting
-P, --skip-path-prompt   Skip per-interface mock path prompts and use defaults
-E, --exclude <glob>     Skip matching source files or directories (repeatable)
    --prune              Delete generated mocks whose interfaces no longer exist or are excluded
```

With `-S`, `-O`, `-A` and `-P` no terminal is needed, so the CLI runs in CI and scripts.

Missing directories are prompted for. Mocks mirror the source tree under the output
directory, each directory suffixed with `_mocks` (e.g. `src/pkg/saver.go` with
`-S src -O tests` gives `tests/pkg_mocks/saver_mock.go`). Interfaces declared directly in
the search directory go to `<output>/mocks/` (e.g. `src/root.go` gives `tests/mocks/root_mock.go`).
The run fails when the search directory is missing or holds a Go file that doesn't parse.

An `--exclude` glob without a slash matches any file or directory name (`-E '*.gen.go'`,
`-E clients`); with a slash it matches the path relative to the search directory
(`-E 'http_api/clients'`).

`--prune` only deletes files written by `mockgen` from a source under the search directory, and
only after every mock was generated. Run it from the same directory as the generation: `mockgen`
records relative source paths.

Interfaces are told apart by name and file: packages may reuse a name. When a file declares
several interfaces, each gets its own mock file, unless their mock paths are the same.
Interfaces that are only type constraints (`~int | ~string`, `comparable`) are skipped.

Mocks are generated in parallel, one `mockgen` process per CPU at most. Interfaces
whose mock paths are the same file are generated one after another. If they come from
different source files, only those of the first one are generated and the others are
reported as failed. A run with a failed mock exits with a non-zero status.

## Development

```bash
make test   # unit tests
make mocks  # regenerate test mocks with this CLI
```

Architecture (hexagonal, wired with `go.uber.org/dig`) is described in [AGENTS.md](AGENTS.md).
