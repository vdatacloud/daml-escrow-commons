package authntest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// tokenLibraries are the modules that read or verify a token. Outside
// commons authn, a service imports none of them (daml-escrow PLAN.md 112.1.8:
// one token decoder).
var tokenLibraries = []string{
	"github.com/golang-jwt/jwt",
	"github.com/coreos/go-oidc",
	"github.com/go-jose/go-jose",
	"gopkg.in/square/go-jose",
	"gopkg.in/go-jose/go-jose",
	"github.com/lestrrat-go/jwx",
	"github.com/dgrijalva/jwt-go",
	"github.com/form3tech-oss/jwt-go",
}

// AssertNoTokenDecoding fails t for each non-test Go file under root that
// imports a token library, so tokens are read only through commons authn.
// skip names directories (relative to root, slash-separated) to leave out,
// such as vendored or generated code. Test files may mint tokens freely.
func AssertNoTokenDecoding(t testing.TB, root string, skip ...string) {
	t.Helper()
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			name := d.Name()
			if rel != "." && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" || name == "testdata" || slices.Contains(skip, rel)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			return nil
		}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			for _, lib := range tokenLibraries {
				if p == lib || strings.HasPrefix(p, lib+"/") {
					t.Errorf("%s imports %s: read tokens through daml-escrow-commons/authn (PLAN.md 112.1.8)", rel, p)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
}
