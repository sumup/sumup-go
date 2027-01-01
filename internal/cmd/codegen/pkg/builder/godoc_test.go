package builder

import (
	"strings"
	"testing"

	"github.com/pb33f/go-yaml"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

func TestOperationDeprecationDocs(t *testing.T) {
	t.Parallel()
	op := &v3.Operation{Summary: "Get widgets", Deprecated: new(true), Extensions: orderedmap.New[string, *yaml.Node]()}
	op.Extensions.Set("x-deprecation-notice", &yaml.Node{Kind: yaml.ScalarNode, Value: "Legacy notice"})
	render := func() string {
		return operationGodoc("List", op)
	}
	if got := render(); strings.Contains(got, "Legacy notice") || !strings.Contains(got, "Deprecated: This operation is deprecated.") {
		t.Fatalf("expected only the standard deprecation marker: %s", got)
	}

	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(`description: Upgrade now.
date: '2027-01-01'
sunset: '2027-07-01'
successor-version: /v2/widgets
documentation: https://example.com/guide`), &doc); err != nil {
		t.Fatal(err)
	}
	op.Extensions.Set("x-deprecation", doc.Content[0])
	got := render()
	for _, want := range []string{"\n// \n// Deprecated:", "Upgrade now.", "Deprecation on 2027-01-01.", "Sunset on 2027-07-01.", "/v2/widgets", "https://example.com/guide"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	op.Deprecated = nil
	if got := render(); strings.Contains(got, "Deprecated:") || !strings.Contains(got, "Sunset on") {
		t.Errorf("schedule without deprecated flag: %s", got)
	}
}

func TestSchemaDeprecationDocs(t *testing.T) {
	t.Parallel()
	schema := &base.Schema{Deprecated: new(true), Extensions: orderedmap.New[string, *yaml.Node]()}
	schema.Extensions.Set("x-deprecation-notice", &yaml.Node{Kind: yaml.ScalarNode, Value: "Old notice"})
	if got := schemaPropertyGodoc(schema); strings.Contains(got, "Old notice") {
		t.Errorf("unexpected legacy notice: %s", got)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte("description: Use roles."), &doc); err != nil {
		t.Fatal(err)
	}
	schema.Extensions.Set("x-deprecation", doc.Content[0])
	if got := schemaPropertyGodoc(schema); !strings.Contains(got, "Deprecated: Use roles.") {
		t.Errorf("missing field guidance: %s", got)
	}
}
