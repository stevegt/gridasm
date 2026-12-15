# Gridasm Architecture

## Authority

Exact protocol documents, Gridasm sources, program-image blocks, and accepted
stack decisions define machine meaning. Generated Go, C, Rust, JavaScript, and
WebAssembly are derived implementations. LLMs may help author languages and
compilers, but deterministic compilation and conformance evidence select the
artifacts used by the machine.

The module is `github.com/stevegt/gridasm`. The root Go package remains
`gridmachine` until its separately tracked rename. No compatibility import
from GridSpec is part of the standalone build.

## Compiler And Disassembler

| Component | Source | Boundary |
| --- | --- | --- |
| Assembly parser and image builder | `assemble.go`, `gridasm*.go` | Gridasm text to canonical program image and required CAS closure |
| Typed Grid IR | `gridir/` | Checked descriptors and deterministic lowering into machine structures |
| Reference ISA executors | `isa_*.go`, `machine.go`, `execute*.go` | Bounded deterministic reduction without ambient side effects |
| Role and service compilers | `target_compile.go`, `service_target.go` | Stored program/module inputs to target-specific derived artifacts |
| Complete-node compiler | `node_compile_v2.go`, `compiler_sources.go` | One role or service plus libgrid, target, and toolchain to a self-contained node |
| Node runtime | `agent_*.go`, `node_*.go`, `libgrid/` | Durable state, peer messages, signatures, capabilities, recovery, and dispatch |
| WebAssembly message boundary | `wasm_message_*.go`, `wasm_module.go` | Canonical Grid messages across application, kernel, and native-host boundaries |
| Local CAS adapter | `cas/`, `directory_store*.go` | Exact CID-addressed bytes in memory or on disk |
| Canonical wire adapter | `gridwire/` | Deterministic Grid-CBOR framing without application policy |

These components have separate protocols and focused tests. Complete workflow
tests supply composition evidence; no monolithic runtime is the sole record of
how they fit together.

## CAS Materialization Boundary

Assembly produces content-addressed program and data blocks plus their required
closure. Compilation and execution use the local CAS through explicit Store
interfaces. CAS is in the build and execution path: generated artifacts do not
replace the canonical program image or its source identities.

Existing `generated/` directories are immutable historical outputs. Their
bytes, directory names, embedded source paths, module paths, receipts, and CIDs
remain unchanged after the repository split. New compiler runs use the
standalone module and receive new identities when their bytes differ.

## Embedded Build Inputs

Each newly compiled result embeds an ordered `build-inputs` chain in its own
bytes. Every step names sorted unique source CIDs and one compiler CID.
`ExtractBuildInputs` reads only artifact bytes. Ordinary loading does not
fetch, resolve, or rehash the named source or compiler blocks, and a receipt
cannot substitute for the embedded chain.

The complete-node compiler embeds its exact source closure through
`NodeCompilerSources`. The source closure is rooted in this repository and
does not read an ambient GridSpec checkout.

## Distributed Execution Boundaries

The Grid virtual machine is the decentralized collection of non-uniform
processors, storage, networks, and side-effect providers owned by different
people and organizations. A local Go process, WebAssembly engine, browser, or
device is one ISA executor, not the whole Grid virtual machine.

An autonomous workflow lets the host build, launch, observe, disrupt, and stop
nodes only. Nodes exchange messages, invoke services, persist state, recover,
and finish the shared workflow themselves. A heterogeneous agent is a complete
node whose application or service logic and libgrid runtime are compiled for
that node's declared target. A target-specific reducer behind a Go node is a
heterogeneous reducer, not a heterogeneous agent.

## Implementation Status

| Property | Current status |
| --- | --- |
| Canonical assembly, program images, reference execution, target compilation, and local CAS use | Implemented and covered by focused tests |
| Embedded source/compiler build-input chains | Implemented for current compiler outputs and extracted from artifact bytes |
| Component composition | Implemented for named tested paths; broader component selection remains active work |
| Autonomous Go nodes with heterogeneous reducers | Implemented as that exact boundary |
| Autonomous heterogeneous-agent workflow | Implemented for the checked native Linux and WASI target matrix |
| Retention promises and reference-set-guided garbage collection | Future work; no provider promise is inferred from local storage |
| Complete CAS migration evidence | Future work; copying some blocks is not a qualified migration |
| Promise-native production micro-ISA | Open design work; current v2 and causal experiments remain qualified only as documented |

No retention, garbage-collection, migration, availability, or service promise
exists merely because a block is present in a local store. Those properties
require named providers, accepted promise semantics, and their own evidence.

## Qualification

The ordinary checks are `go test ./...`, `go vet ./...`, `errcheck ./...`,
stack validation, `git diff --check`, and repository integrity checks. The
scripts under `scripts/` exercise the separately named Docker, target,
autonomous, heterogeneous-reducer, heterogeneous-agent, Rust, and WebAssembly
boundaries. An unexpected or inconclusive result stops dependent qualification.
