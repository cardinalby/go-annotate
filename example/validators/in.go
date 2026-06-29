package validators

import (
	"fmt"

	"cardinalby/go-annotate"
)

type InValidator struct {
	annotate.FieldAnnotation
	Values []any
}

func In(values ...any) InValidator {
	return InValidator{
		Values: values,
	}
}

func (v InValidator) Validate(value any) error {
	for _, v := range v.Values {
		if v == value {
			return nil
		}
	}
	return fmt.Errorf("value '%v' is not in the allowed set %v", value, v.Values)
}

func (v InValidator) Introspect() (name string, params map[string]any) {
	return "in", map[string]any{
		"values": v.Values,
	}
}

func (v InValidator) AnnotationConfig() annotate.AnnotationConfig {
	return annotate.AnnotationConfig{
		// how to restrict to only comparable types?
	}
}
