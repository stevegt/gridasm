# GridSpec To Gridasm Migration

## Source And Extracted History

The standalone history was filtered from these exact GridSpec refs:

- `main`: `1d87e76cd55854802b7b947ccefdc762347be155`
- `experiment/causal-microsequencer`:
  `f5662bb5315b330c28f6ac2211684096eb9d8ebe`

The experiment was 26 commits ahead of main, and main was its ancestor. Empty
commits were retained during filtering so the extracted experiment remains
exactly 26 commits ahead. Before standalone adaptation, the filtered refs were:

- `main`: `4036997b9f2a6d2664e62ec00805894d7acec6c9`
- `experiment/causal-microsequencer`:
  `0c6754756d04817ff3d9cf57761afd37d744e83d`

## Path Mapping

- GridSpec `x/grid-machine-language/**` became the Gridasm repository root.
- GridSpec `compiler_sources.go` became the root package's embedded compiler
  closure and now uses root-relative patterns.
- GridSpec `cas/**` and `gridwire/**` were copied with history and remain
  independent packages in both repositories.
- The seven machine qualification scripts stayed under `scripts/` with
  standalone root paths.
- The causal-microsequencer workflow stayed under `.github/workflows/` and
  now runs from the root on both maintained branches.

The copied tree identities before standalone adaptation were:

| Tree | Main | Experiment |
| --- | --- | --- |
| `generated/` | `9a072f5b6dff9f83d7c1b97f049abfb9d3010307` | same |
| `cas/` | `18ef57a2d85378b8e09e2fbf933e1c1b0930cb3d` | same |
| `gridwire/` | `75509dc20124951b3817c9318722941ea2d5e76f` | same |

## Immutable Generated Outputs

Existing generated files were copied without modification. Some retain the old
GridSpec module or source path in their own bytes and in human-readable
historical instructions. Those strings are part of the preserved artifact or
its evidence, not an active standalone import or compatibility mode. Rewriting
them would change bytes, build-input records, receipts, and CIDs.

Maintained compiler sources, templates, Dockerfiles, scripts, and workflow
commands use `github.com/stevegt/gridasm` and root-relative paths. A new build
therefore creates new output identities when the bytes change.

## Stack Ownership

All machine-language runnable, completed, and wontfix records move to this
repository with new IDs. Each imported record keeps its original GridSpec ID in
Source evidence, rewrites active paths to the standalone layout, and preserves
dependency order through batch import aliases. GridSpec removes those originals
only after both Gridasm branches are published and verified from a fresh clone.

The separate task to rename the Go package from `gridmachine` to `gridasm`
belongs to this repository and follows the promise-native micro-ISA decision in
processing order.

## GridSpec Cleanup Gate

GridSpec cleanup is permitted only after:

1. the extracted experiment branch passes its focused and complete suites;
2. it is merged into standalone main with identical resulting trees;
3. both standalone branches are published;
4. a fresh clone passes qualification without a GridSpec checkout or local
   module replacement; and
5. copied generated-tree bytes still match their recorded tree identity.

GridSpec then retains its own `cas/` and `gridwire/`, removes the extracted
machine implementation and scripts from main, archives the old experiment tip
under `archive/gridasm-split-source`, and removes its obsolete experiment
branch.
