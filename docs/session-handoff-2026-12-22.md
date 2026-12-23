# Gridasm / PromiseGrid session handoff — 2026-12-22

**Audience:** Steve Traugott and the next collaborating model (including Perplexity). This is a project handoff, not a new protocol specification or a claim of implementation completion. Read it alongside the repository's actual specifications and task stack. It records the conversation through the decision to transfer work to another model.

## 1. Resume here

Repository: https://github.com/stevegt/gridasm (standalone extraction of the former GridSpec machine-language experiment, originally under https://github.com/stevegt/gridspec/tree/experiment/causal-microsequencer/x/grid-machine-language).

Working branch: `architecture/meta-assembly-reconciliation`. Prior to this handoff commit, its verified tip was `a193615aff1a997df54108ddd1c363e53d82e8e7`. The immediate runnable task is **1797113050106423540 — Reconcile Gridasm meta-assembly architecture**. The governing decision **1797112938636902630 — Reconsider Grid promise micro-ISA** remains open. Do not start from scratch, repeat the remote stack experiment, or assume that directory moves were approved or performed.

First read [AGENTS.md](../AGENTS.md), [README.md](../README.md), [architecture](architecture.md), [reconciliation](meta-assembly-reconciliation.md), [migration](migration.md), and [runnable stack](../stacks/default/default.md). Read the repo-local gridlang, commit and todo-stack procedures. Verify the live refs and stack top, then inventory real implementation dependencies and decide whether any physical reorganization is useful. Separately, the owner wants to tag the merged experiment tip and delete its branch; this is not done.

## 2. Project intent and architectural context

PromiseGrid is conceived as a decentralized virtual machine: a changing collection of independently owned processors, storage, networks, agents and effect controllers. A local interpreter or generated binary is only an executor within the Grid, not the whole VM. Nodes need not have identical architectures. Programs can be durable across human-scale delays, recover from interruption, and express explicit authority and causal evidence. Do not confuse this with a blockchain, universal ledger, or centralized workflow controller.

A motivating application is an order-fulfillment system: web storefront, accounting, supplier procurement, manufacturing and carrier/UPS label printing. CD International buys upstream components/materials and manufactures cable assemblies itself; do not model it as outsourcing its own manufacturing. Earlier attempts to build a shipping application straight from Markdown without clearly defined machine semantics and language layers motivated a more rigorous bottom-up design. The broader goal is executable domain-specific specifications: DSLs for applications, deterministic lowering/assembly against a selected machine definition, and target-specific realizations. GPU floating-point reductions can be non-associative and order-dependent; arbitrary native implementation choices and prose specifications alone do not establish deterministic equivalence. Define canonical observable semantics and verify implementations.

The relevant distinction is:

- **Gridasm:** definition-driven meta-assembly syntax and deterministic assembly mechanism; not a universal hard-coded application ISA. AMDASM and bit-slice architecture are useful precedents, not adopted specifications.
- **Machine definition:** selected instruction vocabulary, operands, types, state/control/transition rules and encoding, including executable meanings. Applications may choose different machine definitions. Distinct incompatible semantics require distinct content identities.
- **Microarchitecture:** implementation strategy and control mechanism (e.g. a causal microsequencer), not synonymous with an application ISA.
- **Target:** concrete backend/executor or physical device (Go, JavaScript/browser, C, Rust, WASM, embedded target, etc.). Different targets can implement a selected machine, and different machines can use the same target. A target language is not in itself a machine definition.

A compiler for one DSL need not emit the same ISA as another. Interoperability requires explicit boundaries, not presumed equivalence. The exact machine selection descriptor, source/compiler closure and finite bootstrap are still design work. A useful possible bootstrap is a small Grid-native base profile with terminal operations, immutable typed microprogram objects and explicit executable CIDs, rather than an infinite self-description recursion or mandatory WASM. Existing v1/v2 encodings and their interpretation stay frozen. No LLM is involved in runtime execution. LLMs may assist design and authoring.

## 3. Promise-native microarchitecture: owner-directed constraints

Read [agent-economy-and-meta-assembly.md](../agent-economy-and-meta-assembly.md), [promise-microarchitecture-proposal.md](../promise-microarchitecture-proposal.md), [microinstruction-basis-proposal.md](../microinstruction-basis-proposal.md), [durable-runtime.md](../durable-runtime.md), [microstep-experiment-profile.md](../microstep-experiment-profile.md), and [machine.md](../machine.md). The first three explicitly distinguish owner direction from proposed, non-normative details. Older GridSpec task ID 1796587742062172819 is mapped to the current governing decision.

- A promise is an agent's voluntary commitment, not an instruction another party is obliged to execute. Model creation, offering, selection, acceptance, invocation, keeping, breaking and observation at a useful low deterministic level; not all phases must be separate messages.
- Separate provider-facing requests from local persistent result-handling continuations. The provider need not know the caller's subsequent executable. A single observation may satisfy multiple authorized continuations.
- A complete continuation description binds the exact executable CID, inputs and causal dependencies. Avoid relying on a fixed template table to identify arbitrary continuations. Explore runtime creation, selection, fork/join, durable acceptance, recoverable outbox, deduplication, replay and restart. Prior fixtures are bounded evidence, not a complete production solution.
- Derive irreducible deterministic primitives before adding sequencing conveniences. Candidate microsequencer roles include accepting evidence, matching dependencies, checking eligibility, executing continuation microcode, and accepting newly created requests/continuations. These are conceptual roles, not a finalized minimal opcode set. Explicitly define completion of finite steps vs long-lived instructions/operations, including operations that take days.
- Conceptual new step boundary: `step(definition CID, state CID, input CID) -> candidate next state CID, ordered candidate outputs, or defined failure`. This is direction, not a frozen ABI. Same selected definition, prior state, input and referenced immutable bytes must yield the same logical result. No ambient time, random numbers, market prices, private keys or network state in the pure step. Supply external observations explicitly. Missing content/local inability to execute is not a semantic trap by default.
- Agent-issued exchangeable capability promises may act as currencies; local exchange rates may proxy trust. Do not impose universal fuel, budget, currency, global exchange rate, ledger or compulsory economic accounting on the new general sequencer. Resource protections remain local and separate; historical frozen v1 fuel semantics must remain intact. Application-specific counters are allowed.
- Cryptography must be selectable per application. Do not change frozen v2 raw Ed25519 key CID and detached-signature semantics; new incompatible crypto profiles require separate identities. Test signing, verification, authority and policy explicitly.
- Preserve canonical CBOR/content-addressed state and explicit authority, evidence and deterministic transitions. Read existing protocols before assigning new wire identities. Test actual lowerings rather than simply renaming a conventional ISA as a micro-ISA.

## 4. Verified branch state and cleanup thread

At the latest branch check before this handoff:
| Ref | SHA | State |
| --- | --- | --- |
| main | 076b3dbbec5c955723c6333021792e2e7819cb22 | Merge commit |
| experiment/causal-microsequencer | 34bc6d626383331cc48a090850cdaa44e94061a2 | Fully merged into main |
| architecture/meta-assembly-reconciliation | a193615aff1a997df54108ddd1c363e53d82e8e7 | Active work branch before handoff |

Main's merge parents were verified directly: `4036997b9f2a6d2664e62ec00805894d7acec6c9` and `34bc6d626383331cc48a090850cdaa44e94061a2`. The second parent is exactly the experiment tip, so no experiment history is unmerged. The architecture branch is for generalizing the design; no claim is made here about its precise fork point beyond the recorded refs.

Owner asked to tag the experiment commit and delete the merged branch. Suggested tag: `causal-microsequencer-baseline` (assistant suggestion, not an established naming policy). Neither operation was performed because the available ChatGPT GitHub connector lacked those mutation methods. Do not confuse this with repository permission denial or a Git limitation. A successor with authenticated native Git can do it after checking live refs and confirming no new commits. Suggested commands (not executed):

```sh
git fetch origin --prune --tags
git rev-parse origin/main origin/experiment/causal-microsequencer
git merge-base --is-ancestor origin/experiment/causal-microsequencer origin/main
# Stop if the ancestry test fails or experiment tip differs from the recorded SHA.
git tag -a causal-microsequencer-baseline 34bc6d626383331cc48a090850cdaa44e94061a2 -m 'Merged causal microsequencer experimental baseline'
git push origin refs/tags/causal-microsequencer-baseline
git ls-remote --tags origin 'refs/tags/causal-microsequencer-baseline*'
# Verify the peeled annotated tag points to the exact expected SHA; then:
git push --force-with-lease=refs/heads/experiment/causal-microsequencer:34bc6d626383331cc48a090850cdaa44e94061a2 origin :refs/heads/experiment/causal-microsequencer
git ls-remote --heads origin experiment/causal-microsequencer
```

If tag already exists, inspect instead of replacing it. Verify the final absence of the remote branch. Do not delete the architecture branch. No local Git checkout or unstaged files were created by the prior assistant; owner workstation state is unknown.

## 5. Completed work in this session (evidence)

1. Remote todo-stack validation workflow committed at `586563925c280f682aea9bcfdef7557906fc5260` (workflow run 1 passed). Workflow [.github/workflows/todo-stack-validation.yml](../.github/workflows/todo-stack-validation.yml) triggers on pushes to architecture branch. It builds the repository's Go executable, validates default stack, peeks top, checks git diff. It is read-only for repository contents.
2. Architecture decision committed at [8c00886](https://github.com/stevegt/gridasm/commit/8c00886d7d127560ae03be0be5fe27ecb50cbb41). [Document](meta-assembly-reconciliation.md) explicitly separates meta-assembler, machine definitions, and targets; keeps ISA v2 as immutable baseline and all nine original acceptance conditions. Owner waived the unavailable decision-first-change procedure for continuing this reconciliation, not the other acceptance rules. Run [2](https://github.com/stevegt/gridasm/actions/runs/51203391806) passed.
3. Added supplemental reconciliation task to runnable stack at [a193615](https://github.com/stevegt/gridasm/commit/a193615aff1a997df54108ddd1c363e53d82e8e7); original governing task unchanged. Connector-side JavaScript parsed all five stack files, checked duplicate IDs, appended task, and used SHA-guarded write. This was explicitly authorized by owner. Original Go tool subsequently accepted the result: [validation run 3](https://github.com/stevegt/gridasm/actions/runs/51204153128), exact head a193615, conclusion success. Validation means stack structure, not completion of the architecture or full code test suite.
4. GitHub showed prior causal microsequencer baseline runs succeeded on [experiment](https://github.com/stevegt/gridasm/actions/runs/49618562088) and [main](https://github.com/stevegt/gridasm/actions/runs/49618547797). Their exact test scope is defined by the workflow, not assumed to prove all current requirements.
5. No source refactor, directory moves, second-machine experiment, new executable ISA or branch cleanup was committed by the prior session. No active Actions run at last status check. The handoff commit may trigger a new stack validation run; inspect the exact new SHA.

## 6. Task stack and tooling thread

Files under `stacks/default/`: `default.md` (runnable, tail is top), `blocked.md`, `inbox.md`, `completed.md`, `wontfix.md`. Read all five. IDs are identities, not priority. The original Go todo-stack source lives at `.agents/skills/todo-stack/scripts/todo-stack/`; syntax and command reference at `.agents/skills/todo-stack/references/todo-stack.md`. The stack controls ordering; specs and decision evidence govern semantics.

Local Git transfer was unreliable in the earlier assistant environment. Remote Actions succeeded but round-trip delays were excessive. The owner and assistant discussed Python vs JavaScript; JavaScript in the connector environment was preferred because it operated on returned file contents directly, with no cross-environment copy. A one-off minimal push operation worked, not a saved reusable JavaScript tool or a complete second implementation. Do not assume code exists in the repo for that prototype. With a normal checkout, prefer the original Go executable. If using connector-only emulation, preserve file syntax, unique IDs, graph references, dependencies, cycles, revision checks and correct order; use the original Go validator as authority. SHA-guarded write on one file does not protect a multi-file snapshot by itself; use appropriate atomic/lease guards for cross-file changes. The owner specifically authorized needed connector-side emulation in this reconciliation; don't generalize it to destructive actions or unrelated repositories.

Build/validate locally where possible:
```sh
(cd .agents/skills/todo-stack/scripts/todo-stack && GOWORK=off go build -o /tmp/todo-stack .)
/tmp/todo-stack validate --scope default
/tmp/todo-stack peek --scope default
```
Use push for new tasks, move for dispositions, keep incomplete work runnable. Use observed revisions via --expect and --expect-item where applicable. Do not use pop for ordinary completion, clear without direct approval, or wontfix without exact owner approval and reason. The Go tool lacks an in-place edit command in the earlier inspection; supplemental task was chosen rather than overwriting the original. Run validation again after changes. When polling Actions use exact full head SHA and event push; distinguish queued, running, completed and conclusion. Don't repeatedly poll without a new finding.

## 7. Governing micro-ISA decision: preserve all nine acceptance requirements

Task 1797112938636902630, actor gridasm. Prerequisite: default/1797112938636902631 (ordinary, conventional ISA v2 baseline). Completed baseline item 1793070676095011425. Original GridSpec ID 1796587742062172819; import alias define_exact_grid_isa. Source of truth: [default stack](../stacks/default/default.md).

1. Study relevant bit-slice and microprogrammed architecture patterns and state exactly which ideas apply to decentralized content-addressed Grid execution.
2. Distinguish ISA, micro-ISA, microinstruction or control-word format, opcode modules, microcode, and implementation-specific microarchitecture.
3. Inventory current ISA v2 operations and primitives and classify each as keep, lower, decompose, or remove; do not assume the current primitive set is correct.
4. Specify promise creation, offering, selection, acceptance, invocation, keeping, breaking, and observation at the lowest useful deterministic level rather than only as side-action or capability metadata.
5. Define canonical machine state, control and next-step rules, the CAS and message boundary, the authority and capability relationship, traps, resource bounds, and content identity.
6. Lower at least one cross-agent promise interaction and one existing workflow fragment to proposed microinstructions and compare them with ISA v2.
7. Decide the assembler, verifier, interpreter, conformance, and compatibility implications; preserve old identities and give an incompatible ISA a new CID.
8. Reconcile dependent libgrid, DSL, Grid IR, WebAssembly, assembler, compiler, and stack work before treating any of it as final.
9. Record unresolved tradeoffs; do not accept a merely conventional ISA renamed as a micro-ISA.

The owner expressed concern on Dec 6 that a bit-slice-inspired micro-ISA might be right, current primitives might be wrong, and promises were not represented at a low enough level. The meta-assembler decision changes the scope from finding one universal replacement ISA to developing one candidate machine definition alongside existing profiles. It does not close these nine requirements.

## 8. Immediate reconciliation task and directory discussion

Task 1797113050106423540, actor gridasm, graph name reconcile_meta_assembly_architecture, no explicit prerequisites. Acceptance:
- Preserve governing decision, nine requirements, prerequisites and source evidence.
- Preserve ISA v2 semantics, content identities and historical generated artifacts.
- Identify machine-specific instruction, encoding, state and execution responsibilities separately from reusable assembly and backend responsibilities.
- Document intended boundaries and a behavior-preserving reorganization plan; do not claim heterogeneous-machine or complete-agent qualification until tested.
- Validate stack with original Go tool and retain unresolved work on runnable stack.

The previous assistant repeatedly described directory reorganization as the next step. Owner asked what reorganization meant; assistant conceded the file-level plan did not exist and moves might not be necessary. This is important: inventory and design the boundaries first, rather than blindly moving files. The repository already contains useful separation. Any physical refactoring should be justified by actual dependencies and accepted by owner if it materially changes scope. No directory move is currently pending in a working tree.

Starting source map (from repository architecture document and tree; not a completed dependency audit):
| Boundary | Current paths |
| --- | --- |
| Assembly parser/image builder | assemble.go, gridasm.go, gridasm_v2.go, gridasm_module.go, assembler_bootstrap.go, selfhost.go, grid-assembler-v1.gridasm |
| Typed IR and lowering | gridir/ (descriptors, verification, lowering, rewrite pipeline and protocol docs) |
| ISA/runtime semantics | isa_*.go, machine.go, execute.go, execute_v1.go, grid_primitive_v3.go |
| Target and role/service compilation | target_compile.go, target_execute.go, target_export.go, service_target.go, target_launchers/, node_compile_v2.go, compiler_sources.go |
| Runtime / complete node | agent_*.go, node_*.go, libgrid/, node_templates/, cmd/ |
| WASM boundary | wasm_message_*.go, wasm_module.go, wat_target.go |
| CAS / canonical wire | cas/, directory_store*.go, gridwire/, targetwire/, carv2.go, transfer_car.go |
| Exact definitions | protocols/; gridir/protocols/; testdata/ |
| Historical evidence | generated/ (immutable), experimental tests, scripts/, Dockerfiles |
| Causal experiments | causal_graph_experiment_test.go, causal_journal_experiment_test.go, causal_restart_experiment_test.go, continuation_description_experiment_test.go, description_batch_experiment_test.go, description_journal_experiment_test.go, dynamic_continuation_experiment_test.go, operation_continuation_experiment_test.go, crypto_policy_experiment_test.go, promise_lifecycle_experiment_test.go |

Go module github.com/stevegt/gridasm; root package still gridmachine. Rename tracked separately; do not introduce an import/API change under the guise of physical layout. Existing generated artifact directory paths, module paths, embedded source paths, receipts, bytes and CIDs must remain unchanged. New artifacts with changed bytes have new identities. Inspect actual source and imports before classifying reusable mechanisms; the file names above are only a map for investigation.

## 9. Qualification and provenance rules

AGENTS.md is mandatory. Exact protocols, sources, program images and accepted decisions define meaning, not generated host code. Every compiled result embeds its ordered build-inputs chain in its own bytes: sorted unique source CIDs and compiler CID per step. ExtractBuildInputs inspects bytes alone; it does not need receipts, fetch or rehash blocks. Explicit requested external closure verification is separate. Small independently tested components and narrow versioned boundaries; provide composition evidence and integration tests. Existing local CAS via adapter is valid; no CAS rewrite prerequisite. Retention promises and selected reference closures govern availability and GC. Migration must preserve canonical bytes/CIDs and verify complete selected closure, with evidence distinguishing full migration from partial copy. State clearly what is implemented, promised and future work.

Distinguish three independent axes: machine definition/ISA, physical execution target/backend, and completeness/autonomy of a node. A host may build, launch, observe, disrupt and stop autonomous nodes, but may not route workflow messages, supply replies, choose transitions, or copy state on their behalf. A JS/Rust/C/WASM/AVR reducer behind a Go runtime is a heterogeneous reducer, not a complete heterogeneous agent. A true heterogeneous agent requires both app/service logic and libgrid compiled for its declared target, with complete-node source maps and build receipts. To claim autonomous heterogeneous agents, both properties must be evidenced in the same run. Report node and reducer target matrices independently. Do not use a heterogeneous-machine test as a substitute for full heterogeneous-agent qualification.

Ordinary suite from README:
```sh
GOWORK=off go test ./...
GOWORK=off go vet ./...
errcheck ./...
todo-stack validate --scope default
```
Use focused conformance and appropriate container tests in scripts/ (test-autonomous-heterogeneous-agents, test-autonomous-go-nodes-heterogeneous-reducers, test-autonomous-node-containers, test-generated-target-agent-containers, test-grid-native-wasm, test-rust-target-container). Record exact commands, target/ISA identities, artifacts, results and failures. Stop dependent qualification on unexpected or inconclusive results. Do not imply suite passed for the architecture changes merely because stack validation passed.

## 10. Proposed continuation sequence

A. Fetch and inspect current branch heads, handoff commit, stack validation and top task. Check actual environment and available permissions (prefer real Git checkout and Go executable over repeated API workarounds). Handle experiment tag/delete as separate owner-requested housekeeping; verify tag and deletion.
B. Read architecture and machine specs alongside relevant implementation sources. Produce explicit inventory of existing semantics vs generic assembly vs target execution vs runtime. Identify concrete hard-coded ISA assumptions and distinguish source syntax from machine descriptor identity. Reconcile docs/machine.md assumptions where appropriate without rewriting historical evidence. Decide whether a code extraction or package move actually improves the separation. No premature mass moves.
C. Map proposed changes to locked acceptance and baseline tests. Establish baseline before code changes; implement smallest behavior-preserving refactor if warranted, preserving canonical bytes, CID, provenance, existing API and generated/ history. Run targeted plus ordinary checks and document results. Keep any unmet criteria open.
D. Demonstrate a second genuinely distinct machine profile via shared assembly mechanism, with explicit selection and deterministic outputs/identities. Design profile/descriptor/bootstrap only as supported by specs and tests. Do not conflate this with a second target backend or complete heterogeneous agents.
E. Resume the governing promise-native micro-ISA decision, derive primitives, lower example workflows, compare v2, and work through all nine conditions. Qualify each claim with exact implementation/test evidence. Update stack through Go tool or explicitly authorized guarded equivalent and validate. Only move completed tasks when all their acceptance evidence exists.
F. The larger direction remains DSLs -> definition-driven Gridasm -> selected machine -> target-specific execution, durable decentralized message/promise workflows and complete-node qualification. Avoid jumping directly to business app code before semantic boundaries are established.

## 11. Collaboration handoff: how to work with Steve

- Work continuously on authorized tasks within actual execution capabilities. Do not make Steve repeatedly say “what are you doing?” merely to initiate the next tool call. A completed individual tool call is not a completed project task.
- In voice, provide concrete progress or blocker updates approximately every 5–10 seconds when possible (owner initially requested 15 seconds, then more frequent). A blocking tool call can prevent an exact cadence; say so rather than inventing progress. Name subject, confirmed result, remaining work. Do not repeat the same empty polling status over and over.
- Owner explicitly requested each paragraph/response end with a sentence stating what the assistant is now doing, running, checking, or whether it is waiting for him. At actual idle/terminal handoff say waiting for the owner, even if no answer/approval is technically necessary. Do not claim ongoing work unless an operation is actually underway; no fictional asynchronous background work.
- Distinguish confirmed facts, planned actions, assumptions, genuine permission requests and blockers. If UI approval is required, identify exact operation, request it once and resume after confirmed approval. Don't ask approval again for previously authorized independent work.
- Earlier assistant repeatedly stopped prematurely, gave contradictory idle/running reports and failed to query Actions by exact SHA; these are workflow failures to avoid, not architectural problems. The user is transferring to another model partly to avoid these issues.
- Keep owner decisions distinct from assistant proposals; preserve earlier accepted constraints. In particular, the tag name is a suggestion, physical reorganization not yet justified, and no universal ISA/fuel. No hidden assumption that a successful stack validator is a full qualification.
- Commit narrowly and report exact branch, path, SHA, verification outcome and outstanding items. If a tool lacks a method, state the specific limitation and use normal supported alternatives when available; don't burn the session trying the same failed path.

## 12. Reference index and limitations

- [Architecture reconciliation](meta-assembly-reconciliation.md) and [architecture](architecture.md) — current direction vs existing component map.
- [Machine](../machine.md), [Gridasm syntax](../gridasm.md), [Grid IR](../gridir/README.md), [protocols](../protocols/) — design and exact implemented contracts.
- [Promise lifecycle proposal](../promise-microarchitecture-proposal.md), [microinstruction basis](../microinstruction-basis-proposal.md), [agent economy](../agent-economy-and-meta-assembly.md) — prior design threads and owner constraints.
- [Plural ISA experiment](../plural-isa-experiment.md), [horizontal experiment](../horizontal-experiment.md), [autonomous heterogeneous agent tests](../autonomous-heterogeneous-agent-test.md) — bounded evidence; read precise claims.
- [Migration](migration.md), [generated evidence](../generated/README.md), existing `docs/PromiseGrid_Architecture_Handoff.pdf` — repository split and older handoff context. Existing PDF was located but not reread for this handoff.
- [Main merge](https://github.com/stevegt/gridasm/commit/076b3dbbec5c955723c6333021792e2e7819cb22), [experiment tip](https://github.com/stevegt/gridasm/commit/34bc6d626383331cc48a090850cdaa44e94061a2), [architecture decision](https://github.com/stevegt/gridasm/commit/8c00886d7d127560ae03be0be5fe27ecb50cbb41), [task update](https://github.com/stevegt/gridasm/commit/a193615aff1a997df54108ddd1c363e53d82e8e7), [stack validation](https://github.com/stevegt/gridasm/actions/runs/51204153128).

This handoff reflects the supplied session transcript, direct repository reads and earlier verified Actions and branch checks. It is not a complete transcription of every past conversation or a new source-code audit. The existing source tree and governing task records remain authoritative. Exact current status after this document is committed must be checked at resume time.
