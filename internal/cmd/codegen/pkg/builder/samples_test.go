package builder

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pb33f/go-yaml"
	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

func TestBuilder_Samples(t *testing.T) {
	t.Parallel()

	repositoryRoot, catalog, expectedSamples := testSampleCatalog(t)
	t.Run("catalog metadata and unique sorted samples", func(t *testing.T) {
		t.Parallel()
		if catalog.SchemaVersion != 1 {
			t.Fatalf("SchemaVersion = %d, want 1", catalog.SchemaVersion)
		}
		if catalog.SDK.Module != "github.com/sumup/sumup-go" {
			t.Fatalf("SDK.Module = %q", catalog.SDK.Module)
		}
		if catalog.Language != "go" {
			t.Fatalf("Language = %q, want go", catalog.Language)
		}
		if catalog.OpenAPIVersion != "1.0.0" {
			t.Fatalf("OpenAPIVersion = %q, want 1.0.0", catalog.OpenAPIVersion)
		}
		if len(catalog.Samples) != expectedSamples {
			t.Fatalf("len(Samples) = %d, want %d", len(catalog.Samples), expectedSamples)
		}
		if !slices.IsSortedFunc(catalog.Samples, func(a, b Sample) int {
			return strings.Compare(a.ID, b.ID)
		}) {
			t.Fatal("samples are not sorted by ID")
		}
		seen := make(map[string]struct{}, len(catalog.Samples))
		for _, sample := range catalog.Samples {
			if _, ok := seen[sample.ID]; ok {
				t.Fatalf("duplicate sample ID %q", sample.ID)
			}
			seen[sample.ID] = struct{}{}
		}
	})
	t.Run("uses request examples and Go literals", func(t *testing.T) {
		t.Parallel()
		createCheckout := sampleByID(t, catalog.Samples, "CreateCheckout.HostedCheckout")
		if !strings.Contains(createCheckout.Source, "sumup.CheckoutsCreateParams{") {
			t.Fatalf("CreateCheckout sample does not use the generated params type:\n%s", createCheckout.Source)
		}
		if !strings.Contains(createCheckout.Source, `CheckoutReference: "b50pr914-6k0e-3091-a592-890010285b3d"`) {
			t.Fatalf("CreateCheckout sample does not use the OpenAPI example:\n%s", createCheckout.Source)
		}
		if !strings.Contains(createCheckout.Source, `new("A sample checkout")`) {
			t.Fatalf("CreateCheckout sample does not use new for a pointer value:\n%s", createCheckout.Source)
		}
		if !strings.Contains(createCheckout.Source, `HostedCheckout: new(sumup.HostedCheckout{`) {
			t.Fatalf("CreateCheckout sample does not use new for a pointer to a struct:\n%s", createCheckout.Source)
		}
		checkout := sampleByID(t, catalog.Samples, "CreateCheckout.Checkout")
		if !strings.Contains(checkout.Source, "time.Date(") {
			t.Fatalf("CreateCheckout sample does not use time.Date for timestamps:\n%s", checkout.Source)
		}
	})
	t.Run("portal JSON contract", func(t *testing.T) {
		t.Parallel()
		encodedSample, err := json.Marshal(sampleByID(t, catalog.Samples, "CreateCheckout.HostedCheckout"))
		if err != nil {
			t.Fatalf("marshal CreateCheckout sample: %v", err)
		}
		if !strings.Contains(string(encodedSample), `"sample":`) {
			t.Fatalf("sample JSON does not preserve the portal contract: %s", encodedSample)
		}
		if strings.Contains(string(encodedSample), `"source":`) {
			t.Fatalf("sample JSON contains internal source field name: %s", encodedSample)
		}
	})
	t.Run("webhook handler", func(t *testing.T) {
		t.Parallel()
		paid := sampleByID(t, catalog.Samples, "CheckoutPaidWebhook")
		if paid.OperationID != paid.ID || paid.EventType != "checkouts.paid" || paid.Path != "" || paid.HTTPMethod != "POST" ||
			!strings.Contains(paid.Source, "events.OnCheckoutPaid(") {
			t.Fatalf("unexpected webhook sample: %+v", paid)
		}
	})

	t.Run("compiled examples", func(t *testing.T) {
		t.Parallel()
		compileSamples(t, repositoryRoot, catalog.Samples)
	})
	t.Run("deterministic output", func(t *testing.T) {
		t.Parallel()

		_, second, _ := testSampleCatalog(t)
		firstJSON, err := json.Marshal(catalog)
		if err != nil {
			t.Fatalf("marshal first catalog: %v", err)
		}
		secondJSON, err := json.Marshal(second)
		if err != nil {
			t.Fatalf("marshal second catalog: %v", err)
		}
		if string(firstJSON) != string(secondJSON) {
			t.Fatal("sample generation is not deterministic")
		}
	})
}

func TestSampleRenderer_value(t *testing.T) {
	t.Parallel()

	propertyExample := func(value string) *base.SchemaProxy {
		return base.CreateSchemaProxy(&base.Schema{
			Type:    []string{"string"},
			Example: &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value},
		})
	}
	declaration := &TypeDeclaration{
		Name: "Request",
		Type: "struct",
		Fields: []StructField{
			{Name: "selected", Type: "string", Schema: propertyExample("property-selected")},
			{Name: "required_fallback", Type: "string", Schema: propertyExample("property-required")},
			{Name: "optional", Type: "string", Optional: true, Schema: propertyExample("property-optional")},
		},
	}
	t.Run("request example takes precedence", func(t *testing.T) {
		t.Parallel()
		renderer := sampleRenderer{
			registry: sampleTypeRegistry{"Request": declaration},
			imports:  make(map[string]struct{}),
		}

		expression, err := renderer.value(
			"Request",
			nil,
			map[string]any{"selected": "request-selected"},
			true,
			true,
		)
		if err != nil {
			t.Fatalf("render request example: %v", err)
		}
		if !strings.Contains(expression, `Selected: "request-selected"`) {
			t.Fatalf("rendered value does not use request example:\n%s", expression)
		}
		if !strings.Contains(expression, `RequiredFallback: "string"`) {
			t.Fatalf("rendered value does not use a neutral fallback for an omitted required field:\n%s", expression)
		}
		if strings.Contains(expression, "property-") || strings.Contains(expression, "Optional:") {
			t.Fatalf("rendered value drills into property examples after selecting a request example:\n%s", expression)
		}
	})
	t.Run("property examples without request example", func(t *testing.T) {
		t.Parallel()
		renderer := sampleRenderer{
			registry: sampleTypeRegistry{"Request": declaration},
			imports:  make(map[string]struct{}),
		}
		expression, err := renderer.value("Request", nil, nil, false, true)
		if err != nil {
			t.Fatalf("render property examples: %v", err)
		}
		for _, value := range []string{"property-selected", "property-required", "property-optional"} {
			if !strings.Contains(expression, strconv.Quote(value)) {
				t.Fatalf("rendered value does not use property example %q when no request example exists:\n%s", value, expression)
			}
		}
	})
}

func testSampleCatalog(t *testing.T) (string, *SampleCatalog, int) {
	t.Helper()

	repositoryRoot, err := filepath.Abs(filepath.Join("..", "..", "..", "..", ".."))
	if err != nil {
		t.Fatalf("resolve repository root: %v", err)
	}
	spec, err := os.ReadFile(filepath.Join(repositoryRoot, "openapi.json"))
	if err != nil {
		t.Fatalf("read OpenAPI document: %v", err)
	}
	document, err := libopenapi.NewDocument(spec)
	if err != nil {
		t.Fatalf("load OpenAPI document: %v", err)
	}
	model, err := document.BuildV3Model()
	if err != nil {
		t.Fatalf("build OpenAPI model: %v", err)
	}

	builder := New(Config{})
	if err := builder.Load(&model.Model); err != nil {
		t.Fatalf("load builder: %v", err)
	}
	catalog, err := builder.Samples("test")
	if err != nil {
		t.Fatalf("generate samples: %v", err)
	}
	expectedSamples := model.Model.Webhooks.Len()
	for _, pathItem := range model.Model.Paths.PathItems.FromOldest() {
		for _, operation := range pathItem.GetOperations().FromOldest() {
			expectedSamples += len(requestExamples(operation))
		}
	}
	return repositoryRoot, catalog, expectedSamples
}

func sampleByID(t *testing.T, samples []Sample, id string) Sample {
	t.Helper()
	for _, sample := range samples {
		if sample.ID == id {
			return sample
		}
	}
	t.Fatalf("sample %q not found", id)
	return Sample{}
}

func compileSamples(t *testing.T, repositoryRoot string, samples []Sample) {
	t.Helper()

	dir := t.TempDir()
	module := fmt.Sprintf(`module generated-samples

go 1.26.0

require github.com/sumup/sumup-go v0.0.0

replace github.com/sumup/sumup-go => %s
`, repositoryRoot)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(module), 0o600); err != nil {
		t.Fatalf("write sample module: %v", err)
	}
	for i, sample := range samples {
		packageDir := filepath.Join(dir, fmt.Sprintf("sample%03d", i))
		if err := os.Mkdir(packageDir, 0o700); err != nil {
			t.Fatalf("create package for %q: %v", sample.ID, err)
		}
		if err := os.WriteFile(filepath.Join(packageDir, "main.go"), []byte(sample.Source), 0o600); err != nil {
			t.Fatalf("write sample %q: %v", sample.ID, err)
		}
	}

	command := exec.CommandContext(t.Context(), "go", "test", "-mod=mod", "./...")
	command.Dir = dir
	command.Env = append(os.Environ(), "GOWORK=off")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("compile generated samples: %v\n%s", err, output)
	}
}
