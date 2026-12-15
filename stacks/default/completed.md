# 1797112938636902631 — Define the exact Grid ISA

## Actor
gridasm

## Purpose
Give compilers, programs, verifiers, and executors one immutable CID that identifies the exact deterministic machine semantics they use.

## Requested result
Define and implement a content-addressed Grid instruction set architecture, then exercise its generic effect boundary with one synthetic typed effect whose application protocol and capability requirement remain outside the ISA.

## Acceptance
- One canonical Grid ISA object and CID directly identify the value model, instruction encoding, machine state, control flow, opcode-module interface, transition rules, traps, and resource-bound semantics.
- Program descriptors target the ISA CID directly, without a redundant target-manifest or machine-profile indirection.
- The ISA defines the generic construction and consumption rules for effect requests and observations but does not absorb application-specific effect semantics, capability grants, scheduling, CAR packaging, or run acceptance.
- Existing frozen v0 and v1 machine, assembler, and program identities remain unchanged; incompatible semantics receive a new ISA identity.
- Effect instructions identify an imported effect-protocol CID rather than a free-form effect-kind string.
- The imported effect protocol binds canonical request and observation contracts to one required capability-class CID without embedding a live grant or conferring authority.
- Assembly, loading, verification, execution, materialization, and CARv2 closure checks reject missing ISA members, mixed instruction families, unlisted effects, wrong contracts, and capability-class mismatches.
- One fabricated effect demonstrates request, suspension, recorded observation, and deterministic resumption without performing external I/O.
- Positive and negative conformance vectors freeze canonical encoding, exact CIDs, failure classifications, and exact-closure behavior.
- Architecture, machine, assembly, and protocol documentation consistently distinguish the ISA, opcode modules, application effect protocols, capability requirements, live authority, and transport packaging.
- `go test ./...`, `go vet ./...`, `go run ./cmd/gridspec vet --profile build`, the Grid-machine race suite, todo-stack validation, and `git diff --check` pass.

## Graph
- Name: define_exact_grid_isa
- Kind: task
- URL: ../machine.md#complete-synthesis

## Prerequisites
None.

## Source evidence
- Repository owner's 2026-10-26 decision to call the semantic target an ISA rather than a target manifest or machine profile
- durable-runtime.md experiment 2
- runtime_wire.go currently encodes an effect kind as free-form text
- gridir/README.md establishes exact compiler conversion targets but not an exact runtime ISA root
- Original GridSpec stack ID: 1793070676095011425

## Details
The ISA is the compiler target and deterministic execution contract. CARv2 already transports exact closures, so the design must not add a packaging manifest under another name. Application-specific effects and live authority remain explicit imports and run-time inputs outside the ISA.

# 1797112938636902632 — Run workflow through agent daemons

## Actor
gridasm

## Purpose
Prove that independent long-running services can execute the same durable workflow without changing its program or machine semantics.

## Requested result
Replace the controlled CARv2 file-delivery harness with independently restarted networked agent daemons while reusing the exact ISA, order-fulfillment program, messages, and conformance vectors.

## Acceptance
- Buyer, accounting, manufacturer, inspector, and both carrier roles run as independent daemons with separate persistent stores and signing keys.
- Daemons exchange the existing canonical handoff, side-effect, continuation, acceptance, signature, and capability objects over an actual socket transport without changing their CIDs.
- Durable inboxes, acknowledgements, retries, duplicate suppression, delayed delivery, reordering, and temporary unavailability are exercised.
- Killing and restarting any daemon preserves its accepted local head and resumes the same workflow run without repeating an accepted side effect.
- The checked-in order-fulfillment program and exact ISA descriptor are reused byte-for-byte; transport concerns do not enter ISA or program semantics.
- The complete validation suite and network race tests pass.

## Graph
- Name: run_workflow_agent_daemons
- Kind: task
- URL: ../durable-runtime.md#cross-process-migration

## Prerequisites
- default/1797112938636902631 | desired | exact ISA and local process proof | ../machine.md#complete-synthesis

## Source evidence
- Repository owner's 2026-10-27 decision to implement the isolated local-process proof now and queue networked daemons next
- Original GridSpec stack ID: 1793113049775302040
- Import alias: define_exact_grid_isa

## Details
The transport may use loopback during automated tests, but it must cross real process and socket boundaries. It must not replace the canonical program or messages with transport-specific equivalents.

# 1797113007163553214 — Compile one Grid program for heterogeneous agents

## Actor
gridasm

## Purpose
Exercise the Grid ISA as machine code for the whole decentralized Grid virtual machine without requiring one universal runtime on every participating host.

## Requested result
Deterministically derive role-restricted JavaScript, freestanding C, WebAssembly, and embedded artifacts from the single accepted order-fulfillment program while retaining its exact program and ISA identities and comparing every implementation with the Go reference executor.

## Acceptance
- Documentation defines the Grid virtual machine as the whole decentralized computer and calls local implementations ISA executors, target artifacts, or host adapters.
- The existing v2 ISA CID and order-workflow program CID remain unchanged.
- A deterministic compiler projects each workflow role, rejects other roles, and records the program, ISA, role, compiler, target, source map, conformance vectors, and artifact root by exact CID.
- Browser JavaScript and freestanding C artifacts are generated; the C artifact builds natively, as WebAssembly without WASI, and for AVR/ATmega328P.
- Target checks compare role dispatch and deterministic reduction with the Go reference executor, including wrong-role and unsupported-operation failures.
- One workflow uses derived artifacts for all six roles, survives restart after every suspension or handoff, and can replace a derived artifact with the reference executor without changing accepted history.
- Generated code has no ambient filesystem, network, clock, randomness, or side-effect authority; host adapters retain CAS, signing, transport, atomic-head, and outside-action responsibilities.
- Local step and data ceilings remain provider promises and recorded activation limits; interpreter fuel is not treated as a universal price or currency.
- Normal repository tests, target-toolchain checks, `go vet ./...`, and todo-stack validation pass.

## Graph
- Name: compile_heterogeneous_grid_agents
- Kind: task
- URL: ../machine.md#heterogeneous-target-implementations

## Prerequisites
- default/1797112938636902632 | desired | durable multi-agent baseline | ../durable-runtime.md#cross-process-migration

## Source evidence
- Repository owner's approved 2026-10-31 Revised Plan v2
- `machine.md` whole-Grid VM and heterogeneous-target model
- Existing exact ISA, order workflow, network daemon, restart, and conformance tests
- Supersedes `default/1797112938636902638`
- Original GridSpec stack ID: 1793470831524524872
- Import alias: run_workflow_agent_daemons

## Details
Keep one authoritative workflow program. Role- and target-specific products are replaceable derived implementations, not separate sources of meaning. The Go executor remains the comparison oracle and optional fallback rather than a mandatory deployed daemon.

# 1797113005890197463 — Execute workflow through generated targets

## Actor
gridasm

## Purpose
Prove that generated target code is executable program output rather than illustrative source that only resembles the in-process reference implementation.

## Requested result
Run the complete restarted six-role order workflow through the actual generated Go, browser JavaScript, native C, no-WASI WebAssembly, and AVR firmware implementations while retaining the same program, ISA, state, message, and accepted-history identities.

## Acceptance
- One documented deterministic step request/result format carries a program counter, decoded state, local limits, and either a reducer result or an explicit failure.
- Thin target launchers adapt that format to generated Go, browser JavaScript, native C, no-WASI WebAssembly, and AVR firmware without giving reducers ambient filesystem, network, clock, randomness, signing, transport, or outside-action access.
- The order workflow executes every role activation through its assigned generated implementation; the test fails if it falls back to `targetExecutor` or the reference interpreter.
- Go and C execute as independently built processes, JavaScript executes in a browser, WebAssembly executes as a linked module, and AVR machine code executes under an emulator.
- Restart after every accepted activation preserves the same state and does not repeat accepted outside actions.
- A reference run and generated-target run produce the same outcomes, messages, transition signatures, accepted local heads, final state, and complete ordered history.
- Wrong-role program counters, malformed requests, reducer traps, local step limits, and unavailable target launchers fail explicitly.
- Generated source and previously retained receipt-CID directories are never removed or replaced; any new generated version is retained alongside them.
- The normal repository validation suite and focused target-launcher, restart, browser, WebAssembly, AVR, and reference-equivalence tests pass.

## Graph
- Name: execute_workflow_through_generated_targets
- Kind: task
- URL: ../machine.md#heterogeneous-target-implementations

## Prerequisites
- default/1797112938636902631 | desired | exact target ISA | ../machine.md#complete-synthesis

## Source evidence
- Repository owner's 2026-11-01 direction to execute the proposed next step
- Commit b3180557f5763b98a680d51bb674e3ec4882cf42 retains six generated role targets
- `target_execute.go` explicitly identifies itself as an in-process durability-test substitute
- Original GridSpec stack ID: 1793579042004157540
- Import alias: define_exact_grid_isa

## Details
Complete this before returning to the modular order-fulfillment DSL task. Keep language-specific launch mechanics outside the pure reducers and compare exact accepted history rather than only final business values.

# 1797112938636902635 — Retain autonomous runtime stores

## Actor
gridasm

## Purpose
Allow an operator to inspect every autonomous node's disk-backed CAS and durable runtime state after a successful or failed container test.

## Requested result
Add an explicit option that writes the autonomous workflow fixture beneath an operator-selected directory instead of an automatically deleted Go test temporary directory.

## Acceptance
- `GRID_AUTONOMOUS_FIXTURE_DIR` selects an explicit absolute fixture directory for `TestAutonomousGeneratedNodeWorkflow`.
- The test refuses a symlink, repository root, filesystem root, or nonempty destination instead of overwriting existing data.
- All eleven `runtime/<node>/store/` directories, the build store, launch CAR, manifest, configurations, keys, generated node executables, and verifier evidence remain available after the test exits.
- Container and Docker-network cleanup still runs normally and does not remove the retained fixture.
- The test prints the retained fixture's absolute path on success and failure.
- Default behavior remains isolated and automatically cleaned when the option is unset.
- Documentation gives an exact invocation and identifies CAS blocks, accepted heads, queues, service ledgers, restart markers, and completion evidence worth inspecting.
- Focused tests cover default cleanup behavior, retained output, collision refusal, and unsafe-path refusal; the normal repository tests pass.

## Graph
- Name: retain_autonomous_runtime_stores
- Kind: task
- URL: ../autonomous-container-test.md#exact-procedure

## Prerequisites
None.

## Source evidence
- Repository owner's 2026-11-03 request to push retention of the last autonomous run's disk-based CAS stores onto the stack
- `autonomous_container_test.go`
- `directory_store.go`
- Original GridSpec stack ID: 1793757109735776523

## Details
Retention is an explicit debugging and audit mode, not a change to node storage semantics. Keep each node's store private and preserve the existing read-only launch-fixture and writable per-node runtime mount separation.

# 1797112938636902636 — Compile complete autonomous heterogeneous agents

## Actor
gridasm

## Purpose
Prove the complete Grid virtual-machine architecture in one run instead of combining an autonomous Go-node test with a separate heterogeneous-reducer test.

## Requested result
Compile each role and service node's application logic and `libgrid` runtime from Gridasm to its declared target, then run the single long-running order workflow across those complete heterogeneous agents without host workflow control.

## Acceptance
- One checked target matrix assigns every role and service a complete-node backend and target, not merely a reducer backend and target.
- Each complete node artifact and build receipt bind the shared program and ISA CIDs, subject, application or service implementation, `libgrid`, compiler, backend, target, source, source map, executable, and conformance evidence.
- Each complete-node source map covers both the application or service logic and the `libgrid` runtime compiled for that same target.
- No non-Go target is implemented as a foreign-language reducer behind a Go node; host adapters contain only the target's explicitly declared primitive boundary.
- Eleven independently restartable nodes exchange signed messages, invoke services, persist private state, recover after forced interruption, and finish the shared workflow while the host only builds, launches, observes, disrupts, and stops containers.
- The verifier checks every complete node's declared backend and target, rejects a mismatched wrapper, verifies all eleven restarts, and rejects pending delivery or repeated outside actions.
- Test names, manifests, documentation, and success output use "autonomous heterogeneous agents" only for this combined proof; the current partial test remains labeled "autonomous Go nodes with heterogeneous reducers."
- Generated outputs remain append-only, and all focused target, container, repository, vet, error-check, and stack validations pass.

## Graph
- Name: compile_autonomous_heterogeneous_agents
- Kind: task
- URL: ../machine.md#autonomous-heterogeneous-agent-acceptance

## Prerequisites
- default/1797112938636902631 | desired | exact Grid ISA | ../machine.md#complete-synthesis

## Source evidence
- Repository owner's 2026-11-05 correction that heterogeneous reducers behind complete Go nodes are not heterogeneous agents
- `AGENTS.md` locked autonomous and heterogeneous workflow definitions
- `autonomous-container-test.md` current partial boundary
- `protocols/grid-node-compiler-v1.md` current complete-Go-node limitation
- Original GridSpec stack ID: 1793922995119102520
- Import alias: define_exact_grid_isa

## Details
Treat the existing Go-node runs as useful partial evidence, not the architectural finish line. Preserve their restart and outside-action tests while adding complete target-language node emitters and one combined acceptance run.

# 1797112938636902637 — Embed build inputs in compiler outputs

## Actor
gridasm

## Purpose
Let an executable identify how it was compiled by inspecting the executable itself.

## Requested result
Embed an ordered `build-inputs` compiler chain in generated source, Grid images, WebAssembly modules, and native executables, and extract it without receipts or CAS access.

## Acceptance
- `BuildInputs` contains ordered `CompileStep` values; each step contains sorted unique source CIDs and one compiler CID.
- Every supported new compiler output embeds the complete known chain in its own bytes.
- `ExtractBuildInputs` reads only artifact bytes and never accepts a receipt or store.
- WebAssembly uses a `grid.build-inputs` custom section, native executables use a deterministic trailer, generated text uses a deterministic trailing comment, and Gridasm CARv2 images contain the typed record.
- Missing or malformed embedded records fail extraction but do not change ordinary loading or execution of older artifacts.
- Focused extraction tests, the normal validation suite, and applicable container workflows pass.

## Graph
- Name: embed_build_inputs_in_compiler_outputs
- Kind: task
- URL: ../docs/architecture.md#compiler-and-disassembler

## Prerequisites
None.

## Source evidence
- Repository owner's correction that the executable itself must contain its source and compiler CIDs
- Repository owner's choice of a full compiler chain named `build-inputs`
- Repository owner's rejection of receipt-based substitution and automatic CAS resolution
- Original GridSpec stack ID: 1795629913811376454

## Details
The embedded CIDs are inspectable claims. Resolving or rehashing referenced source and compiler blocks is separate work and is not performed by extraction or ordinary execution.
