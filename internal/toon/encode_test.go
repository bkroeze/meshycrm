package toon

import (
	"strings"
	"testing"
)

func TestValueQuotesTOONSpecialCases(t *testing.T) {
	cases := map[string]string{
		"":             `""`,
		"true":         `"true"`,
		"123":          `"123"`,
		"hello, world": `"hello, world"`,
		"key: value":   `"key: value"`,
		"-draft":       `"-draft"`,
		" padded ":     `" padded "`,
		"line\nbreak":  `"line\nbreak"`,
		"plain text":   "plain text",
	}
	for input, want := range cases {
		if got := Value(input); got != want {
			t.Fatalf("Value(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestBuilderTableHasCountAndNoTrailingNewline(t *testing.T) {
	b := New()
	b.Table("contacts", []string{"id", "name"}, [][]string{{"contact_1", "Ada"}, {"contact_2", "hello, world"}})
	got := b.String()
	if strings.HasSuffix(got, "\n") {
		t.Fatal("TOON output must not include an automatic trailing newline")
	}
	want := "contacts[2]{id,name}:\n  contact_1,Ada\n  contact_2,\"hello, world\""
	if got != want {
		t.Fatalf("unexpected table:\n%s", got)
	}
}
