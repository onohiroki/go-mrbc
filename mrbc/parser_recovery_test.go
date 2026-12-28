package mrbc_test

import (
	"context"
	"strings"
	"testing"

	"github.com/onohiroki/go-mrbc/mrbc"
)

// A Prism memory access trap while parsing deeply nested input must not
// poison the shared parser for later compilations in the same process.
func TestSharedParserRecoversAfterTrap(t *testing.T) {
	ctx := context.Background()
	deep := strings.Repeat("(", 1000) + "1" + strings.Repeat(")", 1000)
	if _, err := mrbc.Compile(ctx, []byte(deep), mrbc.Options{FilePath: "deep.rb", Eval: true}); err == nil {
		t.Fatal("deeply nested eval source compiled, want parse error")
	}
	big := `"` + strings.Repeat("x", 65535) + `"`
	if _, err := mrbc.Compile(ctx, []byte(big), mrbc.Options{FilePath: "big.rb", Eval: true}); err != nil {
		t.Fatalf("compile after parser trap: %v", err)
	}
	if _, err := mrbc.Compile(ctx, []byte("1 + 2\n"), mrbc.Options{FilePath: "normal.rb"}); err != nil {
		t.Fatalf("normal compile after parser trap: %v", err)
	}
}
