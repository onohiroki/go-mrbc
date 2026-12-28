# Compatibility

## Target

- Bytecode format: **RITE 04.00**
- VM: **mruby 4.1.1**
- Parser: Prism 1.9.0 (commit `c0e3781`, translated to Go with wasm2go)
- Reference compiler: default `mrbc` from mruby 4.1.1

The acceptance criterion is **behavioral compatibility**: a program compiled by
`go-mrbc` must produce the same observable behavior as the same program
compiled by `mrbc` when both run on mruby 4.1.1. Output, raised errors, and
exit status are compared. The 4.0.0 VM is not a target: `defined?` bytecode
calls private Kernel helpers added in 4.1.1.

Byte-for-byte identical `.mrb` output is explicitly not a goal. `go-mrbc` does
not run a peephole optimizer and compiles many operators as ordinary method
calls, so its bytecode is larger than `mrbc`'s. Default `mrbc` emits optimized
opcodes. In the rare case where a core operator such as `Integer#+` is
redefined, the `SEND` form used by `go-mrbc` reaches the redefinition while the
optimized opcode may not. Such differences are documented as intentional.

## Supported today

The following table describes the implementation target of the current
milestones. Features are enabled as their compiler support lands.

| Feature | Status |
| --- | --- |
| `nil`, `true`, `false` | Supported |
| Integers (32/64-bit and big integers), `Rational` and `Imaginary` literals | Supported |
| Floats | Supported |
| Strings, symbols, string interpolation | Supported |
| Interpolated symbols (`:"a#{x}b"`) and xstrings | Supported |
| Regular expression literals, interpolation, and match globals | Supported (`mruby-regexp` is in the 4.1.1 default gembox) |
| Arrays, hashes, ranges (including beginless and endless) | Supported |
| Array and hash splats (`[1, *a]`, `{**h}`) | Supported |
| `%w` word arrays | Supported |
| Local variables and closures | Supported |
| Global variables, numbered references (`$1`) and backreferences (`$&`) | Supported |
| Instance and class variables | Supported |
| Constants (writes, reads, `A::B` reads/writes, and operator assignment) | Supported |
| Operator assignment (locals, globals, ivars, cvars, attributes, index) | Supported |
| `if` / `unless` / `elsif` / `while` / `until` (including `begin ... end` forms) | Supported |
| `case` / `when` (including `when *values`) | Supported |
| `&&`, `||`, `!` | Supported |
| Method calls, positional arguments, safe navigation (`&.`) | Supported |
| Calls with more than 14 positional arguments | Supported (packed array) |
| Braceless hashes in argument lists | Supported (keyword hash semantics) |
| `def` with required, optional, post, rest, and keyword parameters | Supported |
| mruby `&nil` formal parameter (rejects blocks) | Supported (go-mrbc extension; see below) |
| Destructured parameters (`def f((a, b))`) | Supported |
| Keyword arguments, splats, and their combinations | Supported |
| Argument forwarding (`...`) and anonymous block forwarding (`&`) | Supported |
| Numbered block parameters (`_1`, `_2`, ...) | Supported |
| Implicit `it` block parameter | Supported |
| Splat arguments and block arguments (`&blk`) | Supported |
| Blocks and `yield` (including splatted and keyword arguments) | Supported |
| `break` / `next` (loops, blocks, lambdas) | Supported |
| `redo` in loops, blocks, and rescue clauses | Supported |
| Lambda capturing method `super`, `yield`, and `...` forwarding | Supported |
| `return` with a single value or multiple values | Supported |
| `raise` | Supported |
| Rightward pattern matching (`value => pattern`) | Supported |
| Pattern-matching predicate (`value in pattern`) | Supported |
| Classes, modules, inheritance, `super` (including from blocks and lambdas) | Supported |
| Nested classes and `A::B` class definitions | Supported |
| Class methods, singleton methods, and `class << self` | Supported |
| `lambda` / `proc` | Supported |
| Multiple assignment (locals, globals, ivars, constants, index, attributes, splats) | Supported |
| Nested and destructuring multiple assignment (`(a, b), c = ...`) | Supported |
| `for` (including destructuring targets) | Supported |
| `begin` / `rescue` / `ensure` / `else` | Supported |
| `retry` / `redo` | Supported |
| `alias` / `undef` | Supported |
| Splat rescue class lists (`rescue *ERRORS`) | Supported |
| `defined?` (static and runtime helper forms) | Supported |
| `__FILE__`, `__LINE__`, `__ENCODING__` | Supported |
| Debug information (`-g`, LVAR/DBG) | Supported |
| Pattern matching (value, variable, capture, array, array rest, find, alternation, hash with `**rest`, guard, pin) | Supported |

Everything listed as supported is exercised by the conformance suite. The
table is kept in sync with the implementation rather than the ambition.

## Known limitations

The current subset is intentionally conservative:

- `yield` is supported in a method body and in blocks or lambdas nested
  inside that method. Yielding from a class body is rejected.
- `super` is supported in methods, blocks, and lambdas that are nested inside
  a method. A top-level block or lambda compiles to a runtime
  `NoMethodError`, matching mruby.
- `alias` is limited to method names; global-variable aliases are rejected.
  mruby 4.1's Prism compiler rejects them as not implemented as well.
- `case/in` without a subject expression is rejected. mruby 4.1's parser does
  not accept it either.
- Dynamic constant names (`A.const_set(name, x)`) are rejected; constant paths
  must be literal when they are assignment targets.
- Regular expression literals compile, and the default mruby 4.1.1 build
  includes `mruby-regexp`; minimal custom builds may still omit it.
- Big integer literals compile, but running them requires an mruby build with
  the `mruby-bigint` mrbgem.
- `shareable_constant_value` magic comments are rejected, matching mruby
  4.1.1's reference compiler, which does not implement `ShareableConstantNode`.
  Encoding magic comments are rejected as unsupported.

These restrictions are checked during compilation and produce
`file:line:column` errors.

## Unsupported syntax

Unsupported constructs produce a compile-time error with a file, line, and
column. They are never silently ignored.

Current explicit rejections include:

- dynamic constant-path operator assignment (`expr::CONST += 1`)
- `BEGIN` / `END` blocks
- `eval`, `load`, and `require` (host responsibilities)
- encoding and `shareable_constant_value` magic comments
- fibers, threads, refinements, and `TracePoint`

## Runtime parity

`cmd/runtimecompat` runs mruby's own test files through both compilers, using
the default `mrbc` as the reference. The primary measurement uses the **mruby
4.1.1 tag** (with the vendored Prism submodule excluded). The 2026-12-17
snapshot covers 135 runnable files:

| Result | Count |
| --- | --- |
| Identical stdout/stderr/exit status | 135 |

Compile parity (`cmd/compat`) over the same tree accepts all 204 files.

The reference `mrbc` 4.1.1 compiler has a few edge-case bugs that `go-mrbc`
does not reproduce. They are kept out of the shared conformance corpus and
covered by `mrbc/reference_bug_test.go`:

- `nil&.x op= v` leaves a stale value in the result register on the nil path.
- `super(...)` inside a method declared with `...` passes garbage arguments.
- Parenthesized nested patterns such as `in (1 | 2)` do not match.
- `&nil` is rejected by the Prism parser (see below).
- `shareable_constant_value` magic comments are rejected as not implemented.

## Semantic notes

### Operators

Arithmetic, comparison, indexing, and unary operators are compiled as method
calls. For example, `a + b` becomes a `SEND` of `:+`. This matches Ruby's
method-dispatch semantics and avoids relying on specialized opcodes before
their behavior is verified. Optimized opcodes may be added later.

### Class and module expressions

A `class`, `module`, or `class << obj` expression evaluates to the value of its
body, matching mruby's `EXEC` result. An empty body evaluates to `nil`.
`class ::C` defines the class at the top level by using `OCLASS` as its outer
scope.

### Constant assignment

Writes through a constant path (`A::X = v`, `A::X += v`, `A::X ||= v`) are
supported when the path is built from literal constants. mruby's `mrbc`
rejects ordinary constant reassignment at compile time; `go-mrbc` does not
enforce that policy, so this is a deliberate superset.

### mruby `&nil`

`def f(&nil)` is mruby-specific syntax that Prism does not accept; mruby
4.1.1's own Prism-based `mrbc` now rejects it. `go-mrbc` keeps support as a
documented extension: it rewrites the four-byte `&nil` sequence to a
same-length sentinel before parsing and marks the parameter as a no-block
parameter. The generated `ENTER` sets mruby's `noblock` aspec bit, so the
4.1.1 VM still raises `ArgumentError` when a block is passed.

### Exceptions

`begin` / `rescue` / `ensure` and the `rescue` modifier are supported,
including multiple rescue clauses, `else`, and rescue-variable binding.
`retry` is supported inside rescue clauses, and `redo` is supported in loops,
blocks, lambdas, and `for` bodies. Ensure handlers run when control leaves the
protected region through `return`, `break`, or `next` because the compiler
emits `JMPUW` for loop jumps and relies on the VM's return unwinding.

The compiler emits mruby's catch-handler table (rescue and ensure entries)
directly. Splat rescue class lists (`rescue *ERRORS`) are compiled by evaluating
the class list and testing it with `__case_eqq`.

### Pattern matching

`case` / `in` supports value patterns (which use `===`), variable bindings,
captures (`pattern => var`), array patterns (including rest and posts),
find patterns, alternation patterns, hash patterns, guards, and pinned
variables or expressions. Array patterns call `deconstruct` and `size` and then
index the result with `[]`; hash patterns call `deconstruct_keys` and use the
same `__pat_values` / `__except` helpers as mruby's compiler. Find patterns
search for the required subsequence and bind the left and right splats.
Regexp captures in patterns write the named local variables through `$~`.
Unmatched patterns raise `NoMatchingPatternError` through `MATCHERR` when there
is no `else` clause.

The rightward form (`value => pattern`) returns the value and raises on a
mismatch. The predicate form (`value in pattern`) returns a boolean and is
supported by mruby 4.1.1 as well. A parenthesized nested pattern such as
`in (1 | 2)` is lowered to the inner pattern by `go-mrbc`; expression patterns
in parentheses match with `===` like CRuby.

### `defined?`

`defined?` never evaluates its operand. Operands whose answer is decidable from
the Prism node kind produce a literal (`"expression"`, `"self"`,
`"local-variable"`, or `"assignment"`). Runtime-resolved operands call the
private `Kernel` helpers added in mruby 4.1: `__defined_ivar?`,
`__defined_const?`, `__defined_const_path?`, `__defined_gvar?`,
`__defined_cvar?`, `__defined_method?`, `__defined_yield?`, and
`__defined_super?`. All other operand kinds produce `nil`, matching the
reference compiler.

### `it` block parameter

The implicit `it` block parameter is compiled as an unnamed required parameter
in slot 1, with `ItLocalVariableReadNode` reading that slot. This matches
mruby 4.1.1's parameter layout and `Proc#parameters` results for both blocks
and lambdas.

### Regular expressions

Regular expression literals compile to `Regexp.compile(source, flags)`, matching
mruby 4.1.1's own compiler. The default mruby 4.1.1 build includes the new
`mruby-regexp` gem. Match globals such as `$~`, `$&`, `$1`, `` $` ``, `$'`,
and `$+` compile through `$~` and the private `__group`, `__pre_match`,
`__post_match`, and `__last_group` methods, matching the 4.1.1 reference.

### Debug information

The compiler emits the LVAR section by default and the DBG section when `-g`
is requested. DBG uses mruby 4.1's packed line map, so runtime backtraces and
error messages include source file names and line numbers. `--remove-lv`
suppresses local variable names.

### Missing standard library

The compiler does not control which mrbgems are linked into the mruby VM. A
method that is unavailable in the target VM will raise `NoMethodError` even if
the script compiles successfully. Users embedding the bytecode should define
and document their runtime profile (core plus selected mrbgems) as part of
their tool, not as part of this compiler.

## CLI compatibility

The `gomrbc` switches follow mruby 4.1.1's `mrbc` where the underlying feature
exists. Note that mruby 4.1.1's `mrbc` is Prism-based and its `--version`
output reports the RITE format and Prism version rather than a mruby release
number; `gomrbc --version` continues to print the go-mrbc version and mruby
target.

- `-c`, `-o<outfile>` (including the attached form and `-o -`), `-v`, and `-g`
  behave like their `mrbc` counterparts.
- `--verbose`, `--remove-lv`, `--no-ext-ops`, `--no-optimize`, `--version`,
  `--copyright`, `-e`, `-E`, and `--` are accepted.
- `--dump-ast`, `--dump-ir`, and `--debug` are gomrbc extensions.
- `--no-ext-ops` reports the first instruction that would need `OP_EXT`, using
  the same `file:line` wording as `mrbc`.
- The default output replaces the source extension with `.mrb`. Unlike `mrbc`,
  gomrbc does not misplace the output when the path has no extension; it
  always appends `.mrb` to the source path.

`-B`/`-S`/`-s` (C source output) and multiple input files are intentionally
out of scope. `go-mrbc` targets the pure-Go toolchain: `go-mrbvm` consumes
`bytecode.Irep` in memory or RITE bytes from a `.mrb` file, so C embedding is
unnecessary. Compile library files separately and preload the `.mrb` files
with go-mrbvm's `-r` option.

## Versioning

The compiler rejects or avoids features that require a different bytecode
format. The RITE 04.00 format and opcode table are unchanged from mruby 4.0.0
to 4.1.1, but the compatibility target, opcode table documentation, and
reference compiler are pinned to mruby 4.1.1. Support for mruby 3.x and for
running 4.1.1-targeted bytecode on the 4.0.0 VM is not planned.
