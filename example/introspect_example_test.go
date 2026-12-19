package example

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate/annotated"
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
	rules := make(map[string]map[string]any)
	structType := reflect.TypeFor[StructT]()
	if structType.Kind() != reflect.Struct {
		return rules
	}
	for _, field := range reflect.VisibleFields(structType) {
		target, _ := annotated.ReflectField(structType, field)
		for _, ann := range target.GetAll[Introspectable]() {
			key := field.Name
			if jsonTag := field.Tag.Get("json"); jsonTag != "" {
				key = jsonTag
			}
			if rules[key] == nil {
				rules[key] = make(map[string]any)
			}
			name, params := ann.Introspect()
			rules[key][name] = params
		}
	}
	return rules
}
