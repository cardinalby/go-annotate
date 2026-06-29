package example

import (
	"encoding/json"
	"testing"

	"cardinalby/go-annotate"

	"github.com/cardinalby/go-fieldsx"
)

func TestExampleIntrospect(t *testing.T) {
	rules := GetValidationRules[User]()
	bytes, _ := json.MarshalIndent(rules, "", "  ")
	t.Logf("%s", bytes)
	// {
	//   "age": {
	//     "max": { "value": 150 },
	//     "required": {}
	//   },
	//   "name": {
	//     "max_len": { "value": 50 }
	//   },
	//   "sex": {
	//     "in": { "values": [ "male", "female" ] }
	//   }
	// }
}

// Introspectable is implemented by annotations that can describe themselves as a named rule with
// parameters. It is unrelated to validators.Validator: an annotation may be one, the other, or both.
type Introspectable interface {
	Introspect() (name string, params map[string]any)
}

// GetValidationRules reports, per field of StructT, the validation rules declared on it: a map from
// the field's json name (or Go name) to a map from rule name to its parameters. Fields without
// introspectable annotations are omitted.
func GetValidationRules[StructT any]() map[string]map[string]any {
	refs, err := fieldsx.RefsFor[StructT]()
	if err != nil {
		return nil // not a struct
	}

	rules := make(map[string]map[string]any)
	for ref := range refs {
		fieldRules := make(map[string]any)
		for _, ann := range annotate.Get[Introspectable](annotate.Field(ref)) {
			name, params := ann.Introspect()
			fieldRules[name] = params
		}
		if len(fieldRules) == 0 {
			continue
		}
		key := ref.Field().Name
		if jsonTag := ref.Field().Tag.Get("json"); jsonTag != "" {
			key = jsonTag
		}
		rules[key] = fieldRules
	}
	return rules
}
