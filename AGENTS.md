# AGENTS.md

This file provides instructions and guardrails for AI coding agents working in this repository. Humans: see
[CONTRIBUTING.md](CONTRIBUTING.md) and the [README](README.md).

## Project Overview & Commands

* **Language / Stack:** Go library for writing protoc plugins. Module path `github.com/lyft/protoc-gen-star/v2`,
  `go 1.17` in `go.mod`. Generating the test data needs `protoc`.
* **Install dependencies:** `go mod download`
* **Set up test data (required before the first test run):** `make bootstrap`
* **Run tests:** `make tests` (`go test -race -cover ./...`), or `make quick` for no race detector or coverage
* **Lint & format:** `pre-commit run --all-files` (runs `golangci-lint`, as CI does). The pinned linter (v1.42.1) can
  fail locally with `could not import unicode ... (typecheck)` errors unrelated to your change. If it does, say so in
  your report, run `go vet ./...` and `gofmt -l .` instead, and leave the lint verdict to CI.
* **Build:** `go build ./...`

## Core Rules for AI Agents

1. **Follow `CONTRIBUTING.md`:** All changes must adhere to the repository's contribution guidelines, including 
   mandatory AI disclosure and human verification requirements. Open an issue first for changes to public API or
   behavior, the `go` directive, a major dependency, or the CI toolchain, and ask the human before starting those.
2. **Scope Discipline:** Only modify files directly relevant to the requested task. Do not refactor unrelated code, 
   alter formatting outside changed blocks, or update dependencies unless explicitly asked.
3. **Verify Before Finishing:** Run the test suite and linter after making edits.  Do not leave broken tests, build 
   errors, or unused imports. Report what you ran and what it printed. If a check fails or you could not run it, say so;
   never claim something is verified when it is not.
4. **No Secret or License Violations:** Never commit API keys, credentials, or `.env` files. Do not copy or reproduce 
   third-party code whose license conflicts with this repository's (Apache 2.0).
5. **Preserve Existing Patterns:** Match the codebase's existing naming conventions, error-handling patterns, and 
   architecture before introducing new abstractions.
6. **No Unrequested Outward Actions:** Do not open issues or pull requests, push, comment, label, close, tag, or bump 
   versions unless the human asks you to.

## Protected Paths (Do Not Modify Without Explicit Approval)

* `.github/workflows/` (CI pipelines)
* `LICENSE`, `CODE_OF_CONDUCT.md`, `.github/CODEOWNERS`
* `go.mod` and `go.sum`: in particular the `go` directive, which is a floor for every downstream user, and dependency
  versions. Dependabot manages the latter.
* `.golangci.yml` and `.pre-commit-config.yaml` (lint configuration)

## Commit & PR Guidance

* Keep commits atomic and descriptive. Keep each PR to one concern.
* When generating commit messages or PR descriptions, include either a `Generated-by: <Agent/Model Name>` or a
  `Co-Authored-By: <Agent/Model Name> <email>` trailer. If your tool already adds a `Co-Authored-By` trailer by
  default, don't add a second one. Summarize what was changed and how it was tested so the human author can review and
  verify it.
* In the PR description, complete the "AI Usage Disclosure" section of the PR template and note any compatibility impact
  on existing plugins.

## Project Layout

* Root package `pgs`:
  * AST entities are one file each: `package.go`, `file.go`, `message.go`, `enum.go`, `service.go`, `field.go`, etc.
  * `ast.go` builds the graph, `node.go` defines `Visitor` and `Walk`, and `module.go`, `generator.go`, `persister.go`
    and `init_option.go` cover plugin execution.
  * `wkt.go` has the well-known-type table.
* `lang/go`: `pgsgo` helpers for Go plugins (names, packages, imports).
* `testutils`: `Loader` (runs protoc to build an AST) and `MockDebugger`.
* `protoc-gen-debug`: writes a `CodeGeneratorRequest` to disk, used to make fixtures.
* `testdata/protoc-gen-example`: a demo plugin.
* Each entity's `accept(Visitor)` walks its children. `Visitor` is a public interface that downstream code implements.

## Testing Notes

* Test data is generated and gitignored: the `code_generator_request.pb.bin` fixtures, `testdata/fdset.bin`, and
  `testdata/generated/`. Stale fixtures cause confusing failures, so re-run `make testdata` after changing anything
  under `testdata/protos` or `testdata/graph`.
* `make testdata` runs `go install` for the pinned `protoc-gen-go`, which writes to the global `GOBIN`. To avoid 
  overwriting the human's copy, set `GOBIN` to a temp directory and put it first on `PATH` before running it.
* CI uses protoc **3.17.0**. Fixtures under `testdata/protos` must parse with it, so do not add proto syntax newer than 
  that (for example, `edition = ...`).
* Tests run in parallel. Run `go test -race ./...` on anything that touches shared state, and use `-count=1` to avoid
  cached results when checking a fix.
* Add a focused regression test with every bug fix, and confirm it fails before the fix and passes after.

## Conventions and Gotchas

* **Keep changes backward compatible.** Adding a method to the `Visitor` interface or another public interface breaks
  every implementer. Grow behavior with an optional interface instead (see the `Exit*` hooks in `node.go`). Do not use
  language features newer than Go 1.17 (for example, generics).
* **Concurrency.** The lazy `Dependents` and `Dependencies` caches on messages and enums are guarded by one global lock,
  `depsMu` in `message.go`. Only the exported accessors take it. The unexported `populate*` and `get*` helpers recurse
  through cyclic message graphs and must never lock. A per-node lock or `sync.Once` would deadlock on recursive 
  messages. `file.Dependents` uses a per-file mutex, which is safe because the import graph is acyclic.
* **Well-known types.** `wktLookup` in `wkt.go` and the `allWKTs` list in `wkt_test.go` must stay in sync. Tests fail if
  a constant is missing from the table.
* **Editions.** PG\* does not resolve edition features yet. For an edition file, `Syntax()` returns `"editions"`, which 
  the proto2 and proto3 helpers do not handle. Do not assume presence, required, or packed answers are right for
  editions.
