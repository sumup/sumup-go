package builder

import (
	"strings"
	"testing"

	"github.com/pb33f/go-yaml"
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
	if got := render(); !strings.Contains(got, "Legacy notice") {
		t.Fatalf("missing legacy notice: %s", got)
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
	if strings.Contains(got, "Legacy notice") {
		t.Errorf("duplicated legacy notice: %s", got)
	}
	op.Deprecated = nil
	if got := render(); strings.Contains(got, "Deprecated:") || !strings.Contains(got, "Sunset on") {
		t.Errorf("schedule without deprecated flag: %s", got)
	}
}
