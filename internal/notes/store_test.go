package notes

import (
	"errors"
	"strings"
	"testing"
)

func TestSearchTerms(t *testing.T) {
	cases := map[string]string{
		"  Hà   Nội 2026 ":                 "Hà Nội 2026",
		`+phở -bò "cà phê"* (x) ~y @3 <z>`: "phở bò cà phê x y 3 z",
		"'; DROP TABLE notes; --":          "DROP TABLE notes",
		"+++***":                           "",
		strings.Repeat("ă", 250):           strings.Repeat("ă", 200),
	}
	for in, want := range cases {
		if got := SearchTerms(in); got != want {
			t.Errorf("SearchTerms(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	body := "  Mua bánh phở  "
	title, b, err := Validate("  Nấu phở bò ", &body)
	if err != nil || title != "Nấu phở bò" || b == nil || *b != "Mua bánh phở" {
		t.Fatalf("got %q %v %v", title, b, err)
	}
	empty := "   "
	if _, b, _ := Validate("x", &empty); b != nil {
		t.Errorf("blank body should become NULL")
	}
	if _, _, err := Validate(strings.Repeat("ă", 200), nil); err != nil {
		t.Errorf("200 characters must be accepted: %v", err)
	}
	var invalid ValidationError
	for _, bad := range []string{"", "   ", strings.Repeat("ă", 201)} {
		if _, _, err := Validate(bad, nil); !errors.As(err, &invalid) {
			t.Errorf("Validate(%q) = %v, want ValidationError", bad, err)
		}
	}
}
