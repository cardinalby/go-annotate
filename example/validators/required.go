package validators

import (
	"fmt"
	"reflect"

	"github.com/cardinalby/go-annotate"
)

type RequiredValidator struct {
	annotate.FieldAnnotation
}

func Required() RequiredValidator {
	return RequiredValidator{}
}

func (RequiredValidator) Validate(value any) error {
	if value == nil {
		return fmt.Errorf("value is required")
	}
	val := reflect.Indirect(reflect.ValueOf(value))
	if !val.IsValid() || val.IsZero() {
		return fmt.Errorf("value is required")
	}
	return nil
}

func (v RequiredValidator) Introspect() (name string, params map[string]any) {
	return "required", map[string]any{}
}
