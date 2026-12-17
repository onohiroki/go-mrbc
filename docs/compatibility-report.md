# Compatibility report

This page records snapshots of the compile-time and runtime parity checks
against mruby 4.1.1. Compile parity checks which files both compilers accept.
Runtime parity compiles the same files with both compilers and compares what
the resulting binaries print and return.

The primary measurement uses the **mruby 4.1.1 tag** and the **default
`mrbc`** (Prism-based, compiler name `HSMK`) as the reference compiler. The
vendored Prism submodule under `mrbgems/mruby-compiler/lib/prism` is excluded
from both scans because it is an external dependency rather than mruby test
input.

## Compile parity: mruby 4.1.1 tag

- Date: 2026-12-17
- Target: mruby 4.1.1 (`350774d83`)
- Reference compiler: default `mrbc` from the 4.1.1 tag (Prism 1.9.0)
- Scope: all `*.rb` files under `test/` and `mrbgems/`, excluding
  `mrbgems/mruby-compiler/lib/prism`
- Files: 204

| Result | Count |
| --- | --- |
| Both compilers accept the file | 204 |
| `mrbc` accepts, `go-mrbc` rejects (gap) | 0 |
| `go-mrbc` accepts, `mrbc` rejects (superset) | 0 |
| Both reject | 0 |

## Runtime parity: mruby 4.1.1 tag

- Date: 2026-12-17
- Scope: test files under `test/t/` and `mrbgems/*/test/`, excluding
  `mrbgems/mruby-compiler/lib/prism`
- Runnable files: 135
- Harness: `cmd/runtimecompat` with `-assert <4.1.1>/test/assert.rb`

| Result | Count |
| --- | --- |
| Identical stdout, stderr, and exit status | 135 |
| Different output | 0 |

Every runnable file compiles and behaves identically to the default `mrbc`
reference.

## Reference compiler divergences

mruby 4.1.1 replaced the lrama-based compiler with a new Prism-based compiler.
A few edge cases in that reference compiler are bugs or limitations rather
than behavior that `go-mrbc` should reproduce. They are kept out of the shared
conformance corpus and covered directly by `mrbc/reference_bug_test.go`:

- **Safe-navigation operator assignment**: `nil&.x op= v` leaves a stale value
  in the destination register on the nil path in reference `mrbc` 4.1.1 (for
  example `p(nil&.x += 5)` prints a stale value). `go-mrbc` evaluates the
  receiver once, skips the RHS and write calls, and returns `nil` like CRuby.
- **Forwarding super in a forwarding method**: an explicit `super(...)` inside
  `def f(...)` passes wrong arguments in reference `mrbc` 4.1.1 and raises
  `ArgumentError (given 15, expected 1)`. `go-mrbc` forwards correctly. The
  `parameters` conformance case was split accordingly.
- **Parenthesized nested patterns**: `in (1 | 2)` does not match in reference
  `mrbc` 4.1.1. `go-mrbc` unwraps the parenthesized pattern.
- **`&nil` parameter**: mruby 4.1.1's Prism parser rejects `def f(&nil)`,
  although the VM still honors the `OP_ENTER` noblock bit. `go-mrbc` keeps the
  feature as an extension via its same-length sentinel rewrite.
- **Magic comments**: `shareable_constant_value` makes reference `mrbc` 4.1.1
  fail with `Not implemented: PM_SHAREABLE_CONSTANT_NODE`. `go-mrbc` rejects
  the magic comment with a located compile error instead of silently ignoring
  it; the fixture that previously contained the comment was adjusted.

Other behavior changes accounted for in the 4.1.1 update:

- Float formatting and `sprintf` precision changed in 4.1.1
  (`1.2345678901234567` prints with full precision and `"%.3e" % 1234.5`
  produces `"1.234e+03"`). The `float_format` and `format_string` expected
  outputs were updated.
- `(2 ** 62).lcm(3)` raises `RangeError` in 4.1.1 for both compilers; the
  previous `numeric_edges` reference divergence no longer exists and its
  `reference_divergence.txt` marker was removed.
- The reference compiler bugs fixed in 4.1.1 (negative immediate folding
  `q + -5` and `next` inside `rescue`) remain as regression tests in
  `mrbc/reference_bug_test.go`.
- NaN self-equality now matches CRuby (`false`) in 4.1.1; the shared corpus
  still does not assert it.

New conformance cases cover `defined?`, `it`, call operator assignment and
safe navigation, implicit-rest block parameters, regular expressions and
backrefs, brace-less variable interpolation, string patterns, the `in`
predicate, and seeded `Random` draws.

## Reproducing

From the repository root, with an mruby 4.1.1 build at `$MRUBY_411`:

```sh
export RBENV_VERSION=mruby-4.1.1
go run ./cmd/compat -fail "$MRUBY_411/test" "$MRUBY_411/mrbgems"
go run ./cmd/runtimecompat -fail -assert "$MRUBY_411/test/assert.rb" \
  "$MRUBY_411/test/t" "$MRUBY_411/mrbgems"
```

The mruby 4.1.1 checkout needs its Prism submodule initialized
(`git submodule update --init --depth 1`). Building the reference from the
tag with `rake` produces both `mruby` and `mrbc` in `build/host/bin`.

Use `-v` for per-file results, or `-json report.json` to write a machine-readable
report. `-fail` makes the harness exit non-zero when a gap or runtime
difference is found.

## Notes

- The conformance corpus is embedded by the `conformance` package and also
  consumed by `go-mrbvm`, so compiler and VM run identical cases.
- The runtime harness prepends mruby's `test/assert.rb`, supplies `t_print`,
  and appends a deterministic summary line so the files can run under a plain
  `mruby` binary instead of `mrbtest`.
- Compile parity means that `go-mrbc` understands the same syntax rather than
  producing byte-identical output.
- Runtime feature coverage depends on the mrbgems linked into the target mruby
  build. mruby 4.1.1's default gembox includes `mruby-regexp`, so regular
  expressions and match globals are exercised by the default build; big
  integer literals still require `mruby-bigint`.
- The error-compatibility test compares exit status and the presence of a
  located diagnostic, not the exact wording. Both compilers now use Prism,
  but their generator diagnostics still differ.
- `TestRandomizedDifferential` generates programs within the supported subset
  and compares both compiled binaries at runtime. It covers arithmetic
  (including bitwise and shift operators), floats, strings, arrays, hashes,
  ranges, control flow, blocks, multiple assignment, pattern matching,
  `rescue`/`ensure`, and classes. A fixed seed is used by default; CI runs 200
  programs.
