package gridmachine

import "embed"

// NodeCompilerSources is the exact project-owned Go source closure available
// to the whole-node compiler. Keeping the embed at the module root lets the
// compiler copy a complete, immutable module without reading the ambient
// checkout during a node build.
//
// The compiler filters tests and unrelated commands before constructing its
// content-addressed compiler and source bundles. Assets referenced by
// go:embed directives in the root Grid machine package are included here
// so a detached bundle can be built in an otherwise empty directory.
//
//go:embed go.mod go.sum cas/*.go gridwire/*.go
//go:embed *.go targetwire/*.go
//go:embed protocols/*.md
//go:embed generated/*.wit
//go:embed libgrid/*.gridasm
//go:embed testdata/*.json testdata/*.gridasm
//go:embed target_launchers/* node_templates/*
//go:embed grid-assembler-v1.gridasm
var NodeCompilerSources embed.FS
