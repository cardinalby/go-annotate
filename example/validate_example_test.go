package example

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate/annotated"
)

func TestExampleValidate(t *testing.T) {
	err := Validate(User{
		Name: "John Doe",
		Age:  200,
		Sex:  "dog",
	})
	t.Logf("%s", err)
	// {
	//   "age": "value 200 exceeds maximum of 150",
	//   "sex": "value 'dog' is not in the allowed set [male female]"
	// }

	var fieldErrs FieldErrors
	if !errors.As(err, &fieldErrs) || len(fieldErrs) != 2 {
		t.Fatalf("expected errors for 2 fields, got %v", err)
	}

	if err := Validate(User{Name: "John Doe", Age: 42, Sex: "male"}); err != nil {
		t.Fatalf("expected no error for a valid user, got %v", err)
	}
}

type FieldErrors map[string]string

func (fe FieldErrors) Error() string {
	bytes, _ := json.MarshalIndent(fe, "", "  ")
	return string(bytes)
}

type Validator interface {
	Validate(value any) error
}

func Validate(obj any) error {
	if validatable, ok := obj.(interface{ Validate() error }); ok {
		return validatable.Validate()
	}

	errs := make(FieldErrors)
	value := reflect.ValueOf(obj)
	// yields nothing if obj is not a struct
	for field, validator := range annotated.ReflectType(value.Type()).IterateFieldsWith[Validator]() {
		fieldValue := value.FieldByIndex(field.Index).Interface()
		if err := validator.Validate(fieldValue); err != nil {
			// use json tag if present as key
			key := field.Name
			if jsonTag := field.Tag.Get("json"); jsonTag != "" {
				key = jsonTag
			}
			errs[key] = err.Error()
		}
	}
	if len(errs) == 0 {
		// do not return an empty FieldErrors: as an error value it would be non-nil
		return nil
	}
	return errs
}
