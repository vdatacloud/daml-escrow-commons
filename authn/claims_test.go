package authn_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/vdatacloud/daml-escrow-commons/authn"
	"github.com/vdatacloud/daml-escrow-commons/authn/authntest"
)

// PLAN.md 112.1.8: every provider's token for the same person reads the same.
func TestClaims_ProviderShapes(t *testing.T) {
	iss := authntest.New(t, "https://idp.example/realms/vdc-us-dev", "daml-escrow")
	v := iss.Verifier()
	for _, s := range authntest.Shapes() {
		t.Run(s.Name, func(t *testing.T) {
			got, err := v.VerifyClaims(context.Background(), iss.Mint(t, authntest.Subject, s.Claims))
			if err != nil {
				t.Fatal(err)
			}
			want := s.Want
			want.Issuer, want.Subject = iss.URL, authntest.Subject
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got  %+v\nwant %+v", got, want)
			}
			p := got.Principal()
			if p.Email != authntest.Email || !p.HasScope("escrow:write") || p.ClientID == "" || p.Claims.ACR != authntest.ACRL3 {
				t.Fatalf("principal %+v", p)
			}
		})
	}
}

func TestClaims_Organizations(t *testing.T) {
	for name, c := range map[string]struct {
		raw  string
		want []authn.Organization
	}{
		"absent": {`{}`, nil},
		"null":   {`{"organization":null}`, nil},
		"json with attributes, sorted": {`{"organization":{"small-co":{"id":"o-s"},"demo-bank":{"id":"o-b","institution":["demo-bank"],"tier":"gold"}}}`,
			[]authn.Organization{{Alias: "demo-bank", ID: "o-b", Attributes: map[string][]string{"institution": {"demo-bank"}, "tier": {"gold"}}},
				{Alias: "small-co", ID: "o-s"}}},
		"aliases":    {`{"organization":["demo-bank","small-co"]}`, []authn.Organization{{Alias: "demo-bank"}, {Alias: "small-co"}}},
		"one alias":  {`{"organization":"demo-bank"}`, []authn.Organization{{Alias: "demo-bank"}}},
		"unreadable": {`{"organization":42}`, []authn.Organization{{}}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := authn.DecodeClaims("iss", "sub", []byte(c.raw))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Organizations, c.want) {
				t.Fatalf("got %+v, want %+v", got.Organizations, c.want)
			}
		})
	}
	o := authn.Organization{Attributes: map[string][]string{"institution": {"a"}, "two": {"a", "b"}, "empty": {""}}}
	if v, ok := o.Attribute("institution"); !ok || v != "a" {
		t.Fatal("single attribute not read")
	}
	for _, name := range []string{"two", "empty", "missing"} {
		if _, ok := o.Attribute(name); ok {
			t.Fatalf("attribute %s read as single", name)
		}
	}
}

func TestClaims_Refuses(t *testing.T) {
	if _, err := authn.DecodeClaims("iss", "sub", []byte(`not json`)); err == nil {
		t.Fatal("no error for an unreadable payload")
	}
}
