// SPDX-License-Identifier: Apache-2.0

package schema_test

import (
	"testing"

	"cuelang.org/go/cue"
)

// nonBlankCases lists values on both sides of #NonBlank. The blank side covers
// every character in the class, since a character missing from it would let a
// value that looks empty through. cmd/internal/cmd/projection keeps the same
// list for the OpenAPI projection; keep the two in step.
var nonBlankCases = []struct {
	name  string
	value string
	blank bool
}{
	{"empty", "", true},
	{"space", " ", true},
	{"tab", "\t", true},
	{"newline", "\n", true},
	{"vertical tab", "\v", true},
	{"form feed", "\f", true},
	{"carriage return", "\r", true},
	{"mixed ASCII whitespace", " \t\r\n ", true},
	{"no-break space", "\u00a0", true},
	{"ogham space mark", "\u1680", true},
	{"en quad", "\u2000", true},
	{"em space", "\u2003", true},
	{"hair space", "\u200a", true},
	{"line separator", "\u2028", true},
	{"paragraph separator", "\u2029", true},
	{"narrow no-break space", "\u202f", true},
	{"medium mathematical space", "\u205f", true},
	{"ideographic space", "\u3000", true},
	{"byte order mark", "\ufeff", true},
	{"single character", "a", false},
	{"padded text", "  text  ", false},
	{"text after a no-break space", "\u00a0x", false},
	{"inner spaces", "two words", false},
	{"non-Latin text", "\u65e5\u672c", false},
	// U+200B is not in JavaScript's \s, so it counts as content, as it does
	// for OpenAPI validators.
	{"zero width space", "\u200b", false},
}

func TestNonBlank(t *testing.T) {
	def := schemaValue.LookupPath(cue.ParsePath("#NonBlank"))
	if def.Err() != nil {
		t.Fatalf("lookup #NonBlank: %v", def.Err())
	}
	for _, tc := range nonBlankCases {
		t.Run(tc.name, func(t *testing.T) {
			err := def.Unify(schemaCtx.Encode(tc.value)).Validate(cue.Concrete(true))
			switch {
			case tc.blank && err == nil:
				t.Errorf("%q is blank, but #NonBlank accepts it", tc.value)
			case !tc.blank && err != nil:
				t.Errorf("%q has content, but #NonBlank rejects it: %v", tc.value, err)
			}
		})
	}
}
