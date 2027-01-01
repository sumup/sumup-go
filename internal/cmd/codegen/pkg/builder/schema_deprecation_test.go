package builder

import (
	"strings"
	"testing"

	"github.com/pb33f/go-yaml"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
)

func TestSchemaDeprecationDescription(t *testing.T) {
	t.Parallel()

	schema := &base.Schema{Deprecated: new(true), Extensions: orderedmap.New[string, *yaml.Node]()}
	schema.Extensions.Set("x-deprecation-notice", &yaml.Node{Kind: yaml.ScalarNode, Value: "Old notice"})
	if got := schemaPropertyGodoc(schema); !strings.Contains(got, "Deprecated: Old notice") {
		t.Fatalf("missing legacy notice: %s", got)
	}

	var doc yaml.Node
	if err := yaml.Unmarshal([]byte("description: Use roles."), &doc); err != nil {
		t.Fatal(err)
	}
	schema.Extensions.Set("x-deprecation", doc.Content[0])
	if got := schemaPropertyGodoc(schema); !strings.Contains(got, "Deprecated: Use roles.") || strings.Contains(got, "Old notice") {
		t.Fatalf("expected only the structured notice: %s", got)
	}
}
