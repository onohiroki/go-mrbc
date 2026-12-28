# go-mrbc

[![CI](https://github.com/onohiroki/go-mrbc/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/onohiroki/go-mrbc/actions/workflows/ci.yml)

A from-scratch Go implementation of mruby's `mrbc` bytecode compiler.

`go-mrbc` parses Ruby with Prism 1.9.0, translated to Go with
[wasm2go](https://github.com/goccy/wasm2go), and produces **RITE 04.00**
bytecode that runs on the official **mruby 4.1.1** virtual machine. Everything
runs in pure Go without cgo or a WebAssembly runtime.

The long-term goal is to use mruby as an embedded macro language for tools
written in Go. The runtime side is
[`go-mrbvm`](https://github.com/onohiroki/go-mrbvm), a pure-Go VM for the same
RITE 04.00 bytecode.

## Background

I started this project after attending hadashiA's talk at RubyKaigi 2026,
[mruby on C#: From VM Implementation to Game Scripting](https://rubykaigi.org/2026/presentations/hadashiA.html).
The talk presents [ChibiRuby](https://github.com/hadashiA/ChibiRuby), a pure-C#
mruby VM, and argues that running mruby without C compilation makes it much
easier to embed in cross-platform applications. I came away with the conclusion
that, when mruby is used as an application's macro language, it should be
implemented in the language the application itself is written in. For a Go
application, that means an mruby implementation in Go.

I first built a pure-Go VM for RITE bytecode. It could run bytecode, but my
intended use — macro scripts supplied as Ruby source — also needed a bytecode
compiler. I discarded that VM and restarted from the compiler in this
repository. The rebuilt VM is
[`go-mrbvm`](https://github.com/onohiroki/go-mrbvm).

A from-scratch compiler was feasible because Prism can be built from its
upstream source and translated from WebAssembly to Go with wasm2go, so mruby's
parser did not have to be reimplemented. The implementation was written
entirely with AI coding assistance.

## The two repositories

```text
Ruby source ──▶ go-mrbc ──▶ RITE 04.00 ──▶ go-mrbvm
                                      └──▶ mruby 4.1.1 (reference)
```

- `go-mrbc` parses Ruby, lowers it, and writes bytecode. It has no dependency
  on the VM.
- `go-mrbvm` executes bytecode. It imports only `go-mrbc/bytecode`, the shared
  RITE model and opcode codec.

The conformance corpus lives here and is consumed by both projects. Release
order, version pinning, and the shared contract are described in
[docs/ecosystem.md](docs/ecosystem.md); tagging is described in
[docs/releasing.md](docs/releasing.md).

## Status

This project is under active development. The RITE writer, opcode codec, Prism
lowering, and the current macro-language milestones are implemented and tested
against mruby 4.1.1: scalars, control flow, methods, blocks, classes, modules,
inheritance, `super`, instance/class variables, constants, keyword arguments,
splats, lambdas, multiple assignment, exceptions, pattern matching, debug
information, `defined?`, `it`, and `raise`.

Against the **mruby 4.1.1 tag** with the **default `mrbc`** as the reference,
**204 of 204 files compile and 135 of 135 runnable files behave identically**
(the vendored Prism submodule under `mrbgems/mruby-compiler/lib/prism` is
excluded from the scan). The reference `mrbc` 4.1.1 compiler itself has a few
documented edge-case bugs that `go-mrbc` does not reproduce; see
[Compatibility report](docs/compatibility-report.md). CI builds mruby 4.1.1
from the tag (with its Prism submodule) and runs both parity harnesses with
`-fail`.

| Component | Status |
| --- | --- |
| RITE 04.00 writer / reader | Implemented |
| Opcode encoder / decoder | Implemented |
| Prism AST lowering | Implemented for the current subset |
| Scalar expressions and control flow | Implemented |
| Big integer literals | Implemented |
| Methods, blocks, and closures | Implemented |
| Classes, modules, and inheritance | Implemented |
| Keyword arguments, splats, forwarders | Implemented |
| Multiple assignment | Implemented |
| `begin` / `rescue` / `ensure` / `retry` | Implemented |
| `alias` / `undef` | Implemented |
| Pattern matching (array rest, find, alternation, hash) | Implemented |
| Debug information (`-g`, LVAR/DBG) | Implemented |
| `defined?` (static and runtime helper forms) | Implemented |
| Implicit `it` block parameter | Implemented |
| Error compatibility and randomized differential tests | Implemented |
| Regex literals and match globals (`mruby-regexp`) | Implemented |
| Peephole optimizer | Not planned initially |

See [Compatibility](docs/compatibility.md) for the exact supported subset and
known limitations.

## Goals

- Compile a practical subset of Ruby to bytecode accepted by mruby 4.1.1.
- Keep the compiler pipeline pure Go. The Prism parser is bundled as generated
  Go code, so the compiler needs no cgo and no WebAssembly runtime.
- Prioritize **behavioral compatibility** with `mrbc` over byte-for-byte
  identical output.
- Keep the bytecode format and opcode definitions reusable by the pure-Go
  `go-mrbvm` runtime.

## Non-goals

- Reimplementing the mruby VM in this repository.
- Bytecode compatibility with mruby 3.x (the target is mruby 4.1.1 only).
- Implementing every Ruby feature. Unsupported syntax is rejected with a
  clear, located compile error instead of being silently miscompiled.
- Compile-time `eval` / `load` / `require` support.

## Requirements

- Go 1.25 or newer
- mruby 4.1.1 (`mrbc` and `mruby`) for the differential test suite
  (optional for building the compiler itself)

The test suite looks for `mruby` and `mrbc` on `PATH`. With rbenv:

```sh
export RBENV_VERSION=mruby-4.1.1
```

Building mruby 4.1.1 from a checkout requires its Prism submodule
(`git submodule update --init --depth 1`).

## Install

```sh
go install github.com/onohiroki/go-mrbc/cmd/gomrbc@latest
```

To build from a checkout instead, see [Build](#build).

## Build

```sh
go build -o gomrbc ./cmd/gomrbc
```

## Usage

```sh
# Compile a script to bytecode
./gomrbc -o hello.mrb examples/hello.rb

# Run it with the official mruby VM
RBENV_VERSION=mruby-4.1.1 mruby hello.mrb

# Syntax check only
./gomrbc -c examples/hello.rb

# Show the code generated for a script
./gomrbc -v -o hello.mrb examples/hello.rb
```

```ruby
# examples/hello.rb
def greet(name)
  puts "hello, #{name}"
end

%w[alice bob].each do |name|
  greet(name)
end
```

## CLI

```
gomrbc [switches] programfile...

  -c           check syntax only
  -o<outfile>  write bytecode to <outfile>; use - for stdout
               (default: <source>.mrb)
  -v           print the version, then turn on verbose mode
  -g           emit debug information (source lines)
  --verbose    print the generated instruction sequence
  --remove-lv  omit local variable information
  --no-ext-ops reject instructions that need an OP_EXT prefix
  --no-optimize disable peephole optimization (currently a no-op)
  --version    print version information
  --copyright  print the copyright
```

The switches follow mruby's `mrbc`, including the attached `-oFILE` form,
`-o -`, the deprecated `-e`/`-E` forms, and `--` to end option parsing. These
gomrbc extensions are also available:

```
  --dump-ast   print the Prism AST as JSON
  --dump-ir    print the lowered intermediate representation
  --debug      alias for -g
```

`-B`/`-S`/`-s` (C source output) and multiple input files are intentionally
not supported. The target toolchain is `go-mrbvm`, which consumes RITE
bytecode directly; C embedding is left to the C mruby build. Compile library
files separately and preload the resulting `.mrb` files with `gomruby -r` or
`gomirb -r` (both accept repeated `-r`).

## Library

The compiler is also available as a Go package.

```go
import (
    "context"

    "github.com/onohiroki/go-mrbc/mrbc"
)

irep, err := mrbc.Compile(ctx, source, mrbc.Options{FilePath: "macro.rb"})
if err != nil {
    // Compile errors carry file/line/column information.
}

binary, err := mrbc.Dump(irep)
```

`mrbc.Dump`, `mrbc.DumpWithOptions`, `mrbc.CompileFile`, and the `gomrbc`
command write `GMRC` in the RITE header compiler-name field, `0000` in the
version field, and a `META` section in `IREP → DBG → LVAR → META → END` order.
The META payload uses `rite-meta/1` and records `language=ruby`,
`compiler=go-mrbc`, and `compiler_version=<mrbc.Version>`. The low-level
`bytecode.DumpBinary` API keeps `HSMK` and emits no META section for reference
compatibility.

```go
meta, found, err := mrbc.ReadMetadata(binary)
// found == true, meta.Language == "ruby", meta.Compiler == "go-mrbc"
```

Evaluator implementations pass the caller's local names and enable evaluator
semantics explicitly:

```go
irep, err := mrbc.Compile(ctx, source, mrbc.Options{
    FilePath:     "(eval)",
    LocalNames:   callerLocals,
    Eval:         true,
    EvalInMethod: true,
})
```

The `bytecode` package contains the shared RITE format model, opcode
definitions, and encoder/decoder. It is intentionally independent of the
parser and compiler so that other tools, including a pure-Go VM, can import
it directly.

### Embedding with go-mrbvm

Compile at runtime and pass the resulting irep to the VM:

```go
irep, err := mrbc.Compile(ctx, source, mrbc.Options{FilePath: "macro.rb"})
// ...
_, err = state.Execute(ctx, irep)
```

For a precompiled macro, write the `.mrb` at build time and embed it with Go's
standard embedding support:

```go
//go:embed app.mrb
var app []byte
```

Load precompiled libraries with `gomruby -r lib.mrb` or `gomirb -r lib.mrb`.
C source output is specific to the C mruby build and is not part of the pure
Go toolchain.

## Architecture

```
Ruby source
    -> internal/prism (Prism 1.9.0 translated to Go via wasm2go)
    -> Prism AST
    -> frontend lowering
    -> internal IR
    -> compiler (scopes, registers, bytecode)
    -> bytecode.Irep
    -> RITE writer
    -> .mrb
    -> go-mrbvm or mruby 4.1.1
```

See [docs/architecture.md](docs/architecture.md) for details.

## Documentation

- [Ecosystem and repository relationship](docs/ecosystem.md)
- [Ecosystem and repository relationship (Japanese)](docs/ecosystem.ja.md)
- [Releasing](docs/releasing.md)
- [Architecture](docs/architecture.md)
- [Bytecode format](docs/bytecode-format.md)
- [Compatibility](docs/compatibility.md)
- [Compatibility report](docs/compatibility-report.md)
- [Testing](docs/testing.md)
- [Roadmap](docs/roadmap.md)
- [go-mrbvm plan](docs/go-mrbvm-plan.md)
- [go-mrbvm plan (Japanese)](docs/go-mrbvm-plan.ja.md)
- [Third-party licenses](THIRD_PARTY_LICENSES.md)
- [Implementation plan (Japanese)](docs/implementation-plan.ja.md)
- [Contributing](CONTRIBUTING.md)

## Development

```sh
make build     # build ./gomrbc
make test      # unit tests and conformance tests
make conformance
make compat    # compile-parity check against mruby's test tree
make runtime   # runtime-parity check against mruby's test tree
```

Conformance tests require mruby 4.1.1 and `mrbc` on `PATH`; see
[Testing](docs/testing.md). The corpus itself lives in
`conformance/testdata/conformance/` and is embedded by the `conformance`
package so that `go-mrbvm` runs the same cases.

## Author

Created and maintained by [onohiroki](https://github.com/onohiroki).

## License

The original source code and documentation in this repository are licensed
under the **MIT License**; see [LICENSE](LICENSE).

The compiler binary links third-party code:

- [Prism](https://github.com/ruby/prism) — MIT, built from source and translated with wasm2go
- [wasm2go](https://github.com/goccy/wasm2go) — MIT

The parser AST binding layer includes code derived from go-ruby-prism v1.3.0
(MIT); see [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md) and
[third_party/](third_party/) for the notices and full license texts. mruby is
referenced as the bytecode and VM specification; no mruby C code is linked.

`.mrb` files generated from user Ruby programs are not claimed by this
project's MIT License. Their licensing is determined by the input program and
the user's own distribution terms.
