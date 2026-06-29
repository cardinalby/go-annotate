package validators

import (
	"fmt"
	"reflect"

	"cardinalby/go-annotate"
)

type MaxLenValidator struct {
	annotate.FieldAnnotation
	Max int
}

var _ annotate.Configurable = MaxLenValidator{}

func MaxLen(max int) MaxLenValidator {
	return MaxLenValidator{
		Max: max,
	}
}

func (v MaxLenValidator) Validate(value any) error {
	switch val := value.(type) {
	case string:
		if len(val) > v.Max {
			return fmt.Errorf("string length %d exceeds maximum length %d", len(val), v.Max)
		}
	case []byte:
		if len(val) > v.Max {
			return fmt.Errorf("byte slice length %d exceeds maximum length %d", len(val), v.Max)
		}
	default:
		// SHOULD NOT happen due to ValidateField config
		return fmt.Errorf("MaxLen validator only supports string and []byte types, got %T", value)
	}
	return nil
}

func (v MaxLenValidator) Introspect() (name string, params map[string]any) {
	return "max_len", map[string]any{
		"value": v.Max,
	}
}

func (v MaxLenValidator) AnnotationConfig() annotate.AnnotationConfig {
	return annotate.AnnotationConfig{
		ValidateField: func(field reflect.StructField) error {
			if field.Type.Kind() != reflect.String && field.Type.Kind() != reflect.Slice {
				return fmt.Errorf(
					"MaxLen validator can only be applied to string or slice fields, got %s",
					field.Type.Kind(),
				)
			}
			return nil
		},
	}
}
