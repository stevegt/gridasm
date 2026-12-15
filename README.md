# Gridasm

Gridasm is the experimental language toolchain and execution substrate for the
decentralized Grid machine. It contains the assembly language, content-addressed
program images, reference executors, deterministic target compilers, complete
node compiler, generated target evidence, and autonomous workflow tests that
previously lived under GridSpec's `x/grid-machine-language/` tree.

The Go module is `github.com/stevegt/gridasm`. Its root Go package remains
`gridmachine` during the repository split; renaming that package is tracked as
separate work so the history move does not also change the public Go API.

## Start Here

- [Machine language design](machine.md) describes the complete experimental
  machine model and identifies implemented and proposed parts.
- [Architecture](docs/architecture.md) maps the standalone source tree to its
  compiler, runtime, CAS, provenance, and deployment boundaries.
- [Migration](docs/migration.md) records the history extraction, path mapping,
  immutable generated artifacts, and cleanup gates.
- [Gridasm syntax](gridasm.md) defines the readable assembly surface.
- [Durable runtime](durable-runtime.md) describes long-running decentralized
  workflows and recovery.

## Repository Layout

- Root `*.go` files implement the assembler, ISA executors, compilers,
  complete-node runtime, and tests.
- `gridir/` implements the typed lower-level representation and lowering.
- `protocols/` contains exact versioned protocol documents embedded by the
  implementation.
- `libgrid/` contains maintained Gridasm runtime and service sources.
- `cas/` and `gridwire/` are the extracted local storage and canonical wire
  adapters used by the machine.
- `generated/` preserves immutable historical outputs. Existing files in that
  tree are not rewritten merely because the repository path changed.
- `scripts/` contains the repeatable container and target qualification
  procedures.

## Validate

```sh
GOWORK=off go test ./...
GOWORK=off go vet ./...
errcheck ./...
todo-stack validate --scope default
```

The container scripts add the autonomous, heterogeneous-reducer,
heterogeneous-agent, Rust, generated-target, and Grid-native WebAssembly
boundaries. Their names and output state which boundary each script proves.

This repository is experimental. A passing reference test qualifies only the
boundary named by that test; it does not turn proposed micro-ISA, retention,
garbage-collection, or migration semantics into accepted behavior.
