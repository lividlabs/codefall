package extensions

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"testing"
)

// The schemas run-agent.sh hands to a harness as a flag. Codex passes each one to its provider as
// a strict output format.
var agentSchemas = []string{
	"shared/consult.schema.json",
	"skills/codefall-review/findings.schema.json",
}

// OpenAI's API refuses a strict output format in which an object's `required` leaves out one of
// its `properties`, and codex on that API then fails every review and consult before the model
// answers (#273). No check in CI reaches that API, so this test holds the rule instead. A property
// that has nothing to say is required and takes `null`.
func TestAgentSchemasRequireEveryProperty(t *testing.T) {
	for _, path := range agentSchemas {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var schema any
		if err := json.Unmarshal(source, &schema); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, missing := range propertiesNotRequired(schema, "") {
			t.Errorf("%s: %s is in properties and not in required", path, missing)
		}
	}
}

// propertiesNotRequired walks a schema and returns the path of every property that its object's
// `required` does not name.
func propertiesNotRequired(node any, at string) []string {
	var missing []string
	switch value := node.(type) {
	case []any:
		for _, item := range value {
			missing = append(missing, propertiesNotRequired(item, at)...)
		}
	case map[string]any:
		if properties, ok := value["properties"].(map[string]any); ok {
			var required []string
			for _, name := range asSlice(value["required"]) {
				if text, ok := name.(string); ok {
					required = append(required, text)
				}
			}
			for name := range properties {
				if !slices.Contains(required, name) {
					missing = append(missing, at+"/"+name)
				}
			}
		}
		for key, child := range value {
			missing = append(missing, propertiesNotRequired(child, at+"/"+key)...)
		}
	}
	sort.Strings(missing)
	return missing
}

func asSlice(value any) []any {
	slice, _ := value.([]any)
	return slice
}
