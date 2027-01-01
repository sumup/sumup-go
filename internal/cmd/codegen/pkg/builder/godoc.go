package builder

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/pb33f/go-yaml"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"

	"github.com/sumup/sumup-go/internal/cmd/codegen/pkg/extension"
)

// operationGodoc creates godoc comment for an operation.
func operationGodoc(name string, operation *v3.Operation) string {
	out := new(strings.Builder)

	fmt.Fprint(out, cmp.Or(operation.Description, operation.Summary, name))

	if operation.ExternalDocs != nil {
		extDescription := operation.ExternalDocs.Description
		if extDescription == "" {
			extDescription = "See"
		}

		fmt.Fprintf(out, "\n%s: %s", extDescription, operation.ExternalDocs.URL)
	}

	if notice := deprecationNotice(operation); notice != "" {
		// Go tooling recognizes Deprecated only at the start of a paragraph.
		out.WriteString("\n\n")
		if operation.Deprecated != nil && *operation.Deprecated {
			out.WriteString("Deprecated: ")
		}
		out.WriteString(notice)
	}

	return formatGodoc(out.String())
}

func deprecationDetails(extensions *orderedmap.Map[string, *yaml.Node]) (string, map[string]string) {
	details, _ := extension.Get[map[string]string](extensions, "x-deprecation")
	description := strings.TrimSpace(details["description"])
	if description == "" {
		description, _ = extension.Get[string](extensions, "x-deprecation-notice")
	}
	return description, details
}

func deprecationNotice(op *v3.Operation) string {
	description, details := deprecationDetails(op.Extensions)
	var parts []string
	if description = strings.Join(strings.Fields(description), " "); description != "" {
		parts = append(parts, description)
	}
	if date := strings.TrimSpace(details["date"]); date != "" {
		parts = append(parts, "Deprecation on "+date+".")
	}
	if sunset := strings.TrimSpace(details["sunset"]); sunset != "" {
		parts = append(parts, "Sunset on "+sunset+".")
	}
	if successor := strings.TrimSpace(details["successor-version"]); successor != "" {
		parts = append(parts, "Use "+successor+" instead.")
	}
	if documentation := strings.TrimSpace(details["documentation"]); documentation != "" {
		parts = append(parts, "See "+documentation)
	}
	if len(parts) == 0 && op.Deprecated != nil && *op.Deprecated {
		return "This operation is deprecated."
	}
	return strings.Join(parts, " ")
}

// operationParamsGodoc creates godoc comment for a struct representing
// parameters of an operation.
func operationParamsGodoc(name string, operation *v3.Operation) string {
	return formatGodoc(fmt.Sprintf("%s are query parameters for %s.", name, operation.OperationId))
}

// clientGodoc creates godoc for a generated client from the OpenAPI tag description.
func clientGodoc(name string, tag *base.Tag) string {
	out := new(strings.Builder)

	fmt.Fprintf(out, "%s provides access to the %s API.", name, cmp.Or(tag.Name, "tag"))

	if strings.TrimSpace(tag.Description) != "" {
		fmt.Fprintf(out, "\n\n%s", strings.TrimSpace(tag.Description))
	}

	return formatGodoc(out.String())
}

// schemaGodoc creates godoc for a schema.
func schemaGodoc(name string, schema *base.Schema) string {
	out := new(strings.Builder)

	if schema.Description != "" {
		fmt.Fprint(out, schema.Description)
	} else {
		fmt.Fprintf(out, "%s is a schema definition.", name)
	}

	writeSchemaMetainfo(out, schema)

	return formatGodoc(out.String())
}

// schemaPropertyGodoc creates godoc for a schema property.
func schemaPropertyGodoc(s *base.Schema) string {
	out := new(strings.Builder)

	fmt.Fprint(out, strings.TrimSpace(s.Description))

	writeSchemaMetainfo(out, s)

	return formatGodoc(out.String())
}

// parameterPropertyGodoc creates godoc for a request parameter property.
func parameterPropertyGodoc(s *v3.Parameter) string {
	out := new(strings.Builder)

	fmt.Fprint(out, strings.TrimSpace(s.Description))

	return formatGodoc(out.String())
}

// writeSchemaMetainfo writes additional schema metainfo such as validations
// into the output.
func writeSchemaMetainfo(out *strings.Builder, schema *base.Schema) {
	if schema.ReadOnly != nil && *schema.ReadOnly {
		fmt.Fprintf(out, "\nRead only")
	}
	if schema.WriteOnly != nil && *schema.WriteOnly {
		fmt.Fprintf(out, "\nWrite only")
	}

	// add format but only if it can't be inferred from the type itself
	if !slices.Contains([]string{"", "date-time", "float"}, schema.Format) {
		fmt.Fprintf(out, "\nFormat: %v", schema.Format)
	}

	if schema.Default != nil {
		var def any
		if err := schema.Default.Decode(&def); err == nil {
			fmt.Fprintf(out, "\nDefault: %v", def)
		} else if defBytes, err := yaml.Marshal(schema.Default); err == nil {
			fmt.Fprintf(out, "\nDefault: %s", defBytes)
		}
	}

	// strings
	if schema.MinLength != nil {
		fmt.Fprintf(out, "\nMin length: %v", *schema.MinLength)
	}
	if schema.MaxLength != nil {
		fmt.Fprintf(out, "\nMax length: %v", *schema.MaxLength)
	}
	if schema.Pattern != "" {
		fmt.Fprintf(out, "\nPattern: %v", schema.Pattern)
	}

	// numbers
	if schema.Minimum != nil {
		fmt.Fprintf(out, "\nMin: %v", *schema.Minimum)
	}
	if schema.Maximum != nil {
		fmt.Fprintf(out, "\nMax: %v", *schema.Maximum)
	}
	if schema.MultipleOf != nil {
		fmt.Fprintf(out, "\nMultiple of: %v", *schema.MultipleOf)
	}

	// arrays
	if schema.UniqueItems != nil && *schema.UniqueItems {
		fmt.Fprintf(out, "\nUnique items only")
	}
	if schema.MinItems != nil {
		fmt.Fprintf(out, "\nMin items: %v", *schema.MinItems)
	}
	if schema.MaxItems != nil {
		fmt.Fprintf(out, "\nMax items: %v", *schema.MaxItems)
	}

	// objects
	if schema.MinProperties != nil {
		fmt.Fprintf(out, "\nMin properties: %v", *schema.MinProperties)
	}
	if schema.MaxProperties != nil {
		fmt.Fprintf(out, "\nMax properties: %v", *schema.MaxProperties)
	}

	if schema.ExternalDocs != nil {
		extDescription := schema.ExternalDocs.Description
		if extDescription == "" {
			extDescription = "See"
		}

		fmt.Fprintf(out, "\n%s: %s", extDescription, schema.ExternalDocs.URL)
	}

	if schema.Deprecated != nil && *schema.Deprecated {
		notice, _ := deprecationDetails(schema.Extensions)
		if notice == "" {
			notice = "this operation is deprecated"
		}
		fmt.Fprintf(out, "\nDeprecated: %s", notice)
	}
}

// splitDocString inserts newlines into doc comments at approximately 100 character intervals.
func formatGodoc(s string) string {
	out := new(strings.Builder)

	sanitisedDescription := strings.ReplaceAll(s, "\n", "\n// ")

	var written int
	for _, subStr := range strings.SplitAfter(sanitisedDescription, " ") {
		if written > 100 {
			// Remove trailing space if inserting a newline.
			out.WriteString(strings.TrimSuffix(subStr, " "))
			out.WriteString("\n// ")
			written = 0

			continue
		}

		ct, _ := out.WriteString(subStr)
		written += ct

		if strings.Contains(subStr, "\n") {
			written = 0
		}
	}

	doc := strings.TrimSuffix(out.String(), "\n// ")
	doc = strings.TrimPrefix(doc, "\n// ")
	return doc
}
