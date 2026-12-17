package mrbc_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/onohiroki/go-mrbc/mrbc"
	"github.com/onohiroki/go-mrbc/toolchain"
)

// These cases pass with go-mrbc but fail with the reference mrbc release
// binary because of compiler bugs that were fixed later in mruby, or because
// the reference compiler itself has a limitation. They stay out of
// testdata/conformance, which compares against the reference compiler, and
// assert the CRuby behavior directly.

// The reference mrbc 4.0.0 compiler folded `q + -5` into SUBI 5, which calls
// `-` on an operator-redefined receiver instead of `+` with -5. go-mrbc only
// folds non-negative immediates, matching Ruby and mruby's later fix (#2557,
// mruby commits b4f645050 and 9f66fb063). The 4.1.1 reference compiler is
// fixed, but the case remains as a regression test.
func TestReferenceNegativeImmediateOperatorOverrideBug(t *testing.T) {
	src := `class Q
  def +(x); ["add", x]; end
  def -(x); ["sub", x]; end
end
q = Q.new
p q + -5
p q - -5
p q + 5
p q - 5
p q + -500
p q - -500
`
	want := "[\"add\", -5]\n[\"sub\", -5]\n[\"add\", 5]\n[\"sub\", 5]\n[\"add\", -500]\n[\"sub\", -500]\n"
	if got := compileAndRunOnMruby(t, src, "negative_immediate.rb"); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// The reference mrbc 4.0.0 compiler let `next` in a rescue clause escape the
// assert block instead of continuing the enclosing loop, so the assertion
// never ran. mruby fixed this in commit c4627a60f; the 4.1.1 reference
// compiler is fixed, and this remains as a regression test.
func TestReferenceNextInsideRescueBug(t *testing.T) {
	src := `i = 0
v = while true
  i += 1
  begin
    raise "e" if i < 3
    break i * 100
  rescue
    next
  end
end
puts v
puts i
`
	want := "300\n3\n"
	if got := compileAndRunOnMruby(t, src, "next_in_rescue.rb"); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// The reference mrbc 4.1.1 compiler miscompiles an explicit `super(...)`
// inside a method declared with `...`, passing garbage arguments
// (ArgumentError: given 15, expected 1). go-mrbc emits the forwarding arrays
// correctly.
func TestReferenceForwardingSuperInForwarderBug(t *testing.T) {
	src := `class PBase
  def f(a, k: 1)
    puts a
    puts k
  end
end
class PChild < PBase
  def f(...)
    super(...)
  end
end
PChild.new.f(8, k: 9)
`
	want := "8\n9\n"
	if got := compileAndRunOnMruby(t, src, "forwarding_super.rb"); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// mruby 4.1.1's Prism-based parser rejects `def f(&nil)`, while the VM still
// honors the OP_ENTER noblock bit. go-mrbc keeps the feature as an extension
// by rewriting `&nil` to a same-length sentinel before parsing.
func TestNoBlockParameterExtension(t *testing.T) {
	src := `def no_block(&nil)
  :called
end
p no_block
begin
  no_block { }
rescue => e
  p e.class
end
`
	want := ":called\nArgumentError\n"
	if got := compileAndRunOnMruby(t, src, "no_block.rb"); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// go-mrbc compiles safe-navigation operator assignment with the receiver
// evaluated once and a nil receiver short-circuiting to nil without evaluating
// the RHS. The reference mrbc 4.1.1 compiler leaves a stale value in the
// result register on the nil path, so this stays out of the shared corpus.
func TestSafeNavigationOperatorAssignment(t *testing.T) {
	src := `class Acc
  attr_accessor :x
  def initialize(x); @x = x; end
end
evaluated = false
r = (nil&.x += (evaluated = true; 5))
p r
p evaluated
p(nil&.x ||= (evaluated = true; 5))
p(nil&.x &&= (evaluated = true; 5))
p evaluated

a = Acc.new(10)
p(a&.x += 5)
p a.x
b = Acc.new(nil)
p(b&.x ||= 7)
p b.x
c = Acc.new(3)
p(c&.x &&= 9)
p c.x

calls = 0
get = -> { calls += 1; Acc.new(1) }
p(get.call.x += 2)
p calls
`
	want := "nil\nfalse\nnil\nnil\nfalse\n15\n15\n7\n7\n9\n9\n3\n1\n"
	if got := compileAndRunOnMruby(t, src, "safe_navigation_assignment.rb"); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// Parentheses in a pattern can wrap a nested pattern (here an alternation).
// go-mrbc unwraps it; the reference mrbc 4.1.1 compiler fails to match it.
func TestParenthesizedPattern(t *testing.T) {
	src := `x = 1
result = case x
         in (1 | 2) then :matched
         else :no
         end
p result
`
	want := ":matched\n"
	if got := compileAndRunOnMruby(t, src, "parenthesized_pattern.rb"); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// compileAndRunOnMruby compiles src with go-mrbc and runs the bytecode with
// the reference mruby binary. It skips when mruby is unavailable.
func compileAndRunOnMruby(t *testing.T, src, file string) string {
	t.Helper()
	mruby, err := toolchain.Find("mruby")
	if err != nil {
		t.Skip("mruby not found in PATH")
	}
	if err := toolchain.RequireVersion(mruby, []string{"-v"}, "mruby 4.1"); err != nil {
		t.Skipf("mruby 4.1.1 is required: %v", err)
	}

	irep, err := mrbc.Compile(context.Background(), []byte(src), mrbc.Options{FilePath: file})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	binary, err := mrbc.Dump(irep)
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	path := filepath.Join(t.TempDir(), "test.mrb")
	if err := os.WriteFile(path, binary, 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := toolchain.Run(mruby, path)
	if err != nil {
		t.Fatalf("run mruby: %v", err)
	}
	if result.ExitCode != 0 {
		t.Fatalf("mruby: exit=%d stdout=%q stderr=%q", result.ExitCode, result.Stdout, result.Stderr)
	}
	return result.Stdout
}
