# Meta-assembly architectural reconciliation

Status: repository-owner architectural direction; implementation and conformance remain open.

Governing task: `1797112938636902630` — Reconsider Grid promise micro-ISA.

## Decision

Gridasm is a meta-assembler, not a universal instruction set. An application may select a machine definition appropriate to its semantics. Separate the assembly syntax and deterministic assembly mechanism from the selected machine's instruction vocabulary, operand rules, state model, control semantics and encoding. Separate both from physical execution targets and backend implementations.

The existing ISA v2 remains an immutable experimental baseline, with its existing identities, semantics and conformance requirements. A promise-native micro-ISA is a candidate machine definition, not an intrinsic instruction vocabulary imposed on every Gridasm program. Incompatible definitions require distinct content identities. No existing protocol, generated artifact, or accepted requirement is changed by this record.

## Consequences

- A program must identify its exact selected machine definition and relevant source/compiler closure. The concrete descriptor format and bootstrap mechanism remain open design work.
- Compilers for different DSLs need not converge on one instruction set; interoperability across machine definitions requires explicit, specified boundaries rather than presumed semantic equivalence.
- The meta-assembler must be deterministic. Preserve embedded build-input chains, canonical identities, source maps and explicit composition evidence under existing repository rules.
- Keep all nine acceptance requirements of the governing micro-ISA task. Its first-principles promise-machine work remains necessary, now understood as the design of one machine profile rather than selection of a universal ISA.
- Preserve the distinction between complete heterogeneous agents and heterogeneous reducers. A heterogeneous-machine experiment must separately establish the selected machine identities and physical target identities, and must not claim autonomous heterogeneous-agent qualification without the existing required evidence.

## Implementation sequence

1. Reconcile the governing task through todo-stack, retaining its acceptance requirements and dependencies.
2. Inventory machine-specific versus meta-assembler responsibilities; reorganize only with behavior-preserving qualification and without rewriting historical generated artifacts.
3. Define and test a second machine profile through the shared assembly mechanism; demonstrate distinct machine identities and deterministic outputs.
4. Qualify the exact implemented boundaries with focused tests and ordinary repository validation. Keep unresolved work on the runnable stack.

The repository owner explicitly waived the unavailable decision-first-change procedure for continuing this reconciliation. Other repository acceptance rules remain in force.
