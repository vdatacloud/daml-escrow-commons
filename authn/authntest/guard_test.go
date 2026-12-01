package authntest

import (
	"os"
	"path/filepath"
	"testing"
)

type recorder struct {
	testing.TB
	errs []string
}

func (r *recorder) Helper()                        {}
func (r *recorder) Errorf(format string, a ...any) { r.errs = append(r.errs, format) }

func TestAssertNoTokenDecoding(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("ok/ok.go", "package ok\nimport _ \"strings\"\n")
	write("ok/mint_test.go", "package ok\nimport _ \"github.com/golang-jwt/jwt/v5\"\n")
	write("gen/skip.go", "package gen\nimport _ \"github.com/coreos/go-oidc/v3/oidc\"\n")

	r := &recorder{TB: t}
	AssertNoTokenDecoding(r, dir, "gen")
	if len(r.errs) != 0 {
		t.Fatalf("clean tree refused: %v", r.errs)
	}

	write("bad/bad.go", "package bad\nimport jwt \"github.com/golang-jwt/jwt/v5\"\nvar _ = jwt.Parse\n")
	r = &recorder{TB: t}
	AssertNoTokenDecoding(r, dir, "gen")
	if len(r.errs) != 1 {
		t.Fatalf("want one refusal, got %d", len(r.errs))
	}
}
