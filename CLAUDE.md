# exhaustruct

A Go static analyzer, built on `golang.org/x/tools/go/analysis`, that reports struct literals with uninitialized
fields. The module is `dev.gaijin.team/go/exhaustruct/v5`.

## Consumers

Two consumers run the analyzer. Verify every change against both.

- **golangci-lint** — imports package `analyzer` and runs it as the linter `exhaustruct_v5`. The exported API of
  `analyzer` is its contract. Its users set options in `.golangci.yaml`, never as flags. golangci-lint supplies the
  types of imported packages from export data, without their source.
- **Direct users** — run the `cmd/exhaustruct` binary, standalone or as `go vet -vettool`, or import `analyzer` into a
  checker of their own. The command-line flags are their contract.

## Constraints

- Pin every version the build uses: Go dependencies through the committed `go.mod` and `go.sum`, each GitHub Action by
  its full commit SHA with the tag in a comment, and the Go versions and the golangci-lint version in
  `.github/workflows/ci.yml` as exact releases. Never depend on `latest`, `stable`, `oldstable`, `check-latest` or
  another moving tag.
