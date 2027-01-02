package builder

import (
	"strings"
	"testing"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
)

func TestCreateFieldsPreservesJSONPropertyNames(t *testing.T) {
	t.Parallel()

	stringProp := func() *base.SchemaProxy {
		return base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}})
	}

	t.Run("object properties", func(t *testing.T) {
		t.Parallel()

		props := orderedmap.New[string, *base.SchemaProxy]()
		props.Set("address_line1", stringProp())
		props.Set("address_line2", stringProp())
		props.Set("firstName", stringProp())
		props.Set("x-custom-id", stringProp())
		props.Set("post_code", stringProp())

		schema := &base.Schema{
			Type:       []string{"object"},
			Properties: props,
			Required:   []string{"address_line2", "x-custom-id"},
		}

		decl, _ := New(Config{}).createObject(schema, "Address")
		rendered := decl.String()
		for _, want := range []string{
			"AddressLine1 *string `json:\"address_line1,omitempty\"`",
			"AddressLine2 string `json:\"address_line2\"`",
			"FirstName *string `json:\"firstName,omitempty\"`",
			"PostCode *string `json:\"post_code,omitempty\"`",
			"XCustomID string `json:\"x-custom-id\"`",
		} {
			if !strings.Contains(rendered, want) {
				t.Errorf("missing %q in:\n%s", want, rendered)
			}
		}
	})

	t.Run("allOf properties", func(t *testing.T) {
		t.Parallel()

		props1 := orderedmap.New[string, *base.SchemaProxy]()
		props1.Set("address_line1", stringProp())

		props2 := orderedmap.New[string, *base.SchemaProxy]()
		props2.Set("address_line2", stringProp())

		schema := &base.Schema{
			AllOf: []*base.SchemaProxy{
				base.CreateSchemaProxy(&base.Schema{
					Type:       []string{"object"},
					Properties: props1,
				}),
				base.CreateSchemaProxy(&base.Schema{
					Type:       []string{"object"},
					Properties: props2,
					Required:   []string{"address_line2"},
				}),
			},
		}

		decl, _ := New(Config{}).createAllOf(schema, "MergedAddress")
		rendered := decl.String()
		for _, want := range []string{
			"AddressLine1 *string `json:\"address_line1,omitempty\"`",
			"AddressLine2 string `json:\"address_line2\"`",
		} {
			if !strings.Contains(rendered, want) {
				t.Errorf("missing %q in:\n%s", want, rendered)
			}
		}
	})

	t.Run("nil and empty properties", func(t *testing.T) {
		t.Parallel()

		b := New(Config{})
		fields, types := b.createFields(nil, "Empty", nil)
		if len(fields) != 0 || len(types) != 0 {
			t.Fatalf("createFields(nil) = (%d fields, %d types), want (0, 0)", len(fields), len(types))
		}

		empty := orderedmap.New[string, *base.SchemaProxy]()
		fields, types = b.createFields(empty, "Empty", nil)
		if len(fields) != 0 || len(types) != 0 {
			t.Fatalf("createFields(empty) = (%d fields, %d types), want (0, 0)", len(fields), len(types))
		}
	})
}
