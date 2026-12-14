// SPDX-License-Identifier: Apache-2.0

package projection

import (
	"path/filepath"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// nonBlankCases mirrors the list in test/text_test.go, which checks the same
// values against #NonBlank in CUE. The two must agree, so keep them in step.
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
	{"zero width space", "\u200b", false},
}

// nonBlankFields names one field per schema that takes #NonBlank, so a field
// that loses the reference in the projection shows up here.
var nonBlankFields = []struct {
	schema, property string
}{
	{"Policy", "title"},
	{"Guideline", "title"},
	{"AuditLog", "summary"},
	{"LexiconTerm", "title"},
	{"Mapping", "source"},
	{"Principle", "description"},
	{"Risk", "title"},
	{"Vector", "title"},
}

func loadOpenAPIDoc(t *testing.T) *openapi3.T {
	t.Helper()
	out := filepath.Join(t.TempDir(), "projection.yaml")
	writeGenerated(t, out, "", "")
	doc, err := openapi3.NewLoader().LoadFromFile(out)
	if err != nil {
		t.Fatalf("the generated document does not load as OpenAPI 3: %v", err)
	}
	return doc
}

func TestNonBlankPattern(t *testing.T) {
	doc := loadOpenAPIDoc(t)
	ref, ok := doc.Components.Schemas["NonBlank"]
	if !ok {
		t.Fatal("NonBlank is not in the generated document")
	}
	for _, tc := range nonBlankCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ref.Value.VisitJSON(tc.value)
			switch {
			case tc.blank && err == nil:
				t.Errorf("%q is blank, but the generated NonBlank schema accepts it", tc.value)
			case !tc.blank && err != nil:
				t.Errorf("%q has content, but the generated NonBlank schema rejects it: %v", tc.value, err)
			}
		})
	}
}

func TestNonBlankFields(t *testing.T) {
	doc := loadOpenAPIDoc(t)
	for _, f := range nonBlankFields {
		t.Run(f.schema+"."+f.property, func(t *testing.T) {
			ref, ok := doc.Components.Schemas[f.schema]
			if !ok {
				t.Fatalf("schema %s is not in the generated document", f.schema)
			}
			prop, ok := ref.Value.Properties[f.property]
			if !ok {
				t.Fatalf("%s has no property %s", f.schema, f.property)
			}
			if err := prop.Value.VisitJSON(" "); err == nil {
				t.Errorf("%s.%s accepts a blank value", f.schema, f.property)
			}
			if err := prop.Value.VisitJSON("text"); err != nil {
				t.Errorf("%s.%s rejects a value with content: %v", f.schema, f.property, err)
			}
		})
	}
}
