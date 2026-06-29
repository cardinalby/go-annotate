package example

import (
	"encoding/json"
	"reflect"
	"testing"

	"cardinalby/go-annotate"

	"github.com/cardinalby/go-fieldsx"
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
	refs, err := fieldsx.Refs(value.Type())
	if err != nil {
		return nil // not a struct
	}
	for ref := range refs {
		for _, validator := range annotate.Get[Validator](annotate.Field(ref)) {
			fieldValue := value.FieldByIndex(ref.Index().Path()).Interface()
			if err := validator.Validate(fieldValue); err != nil {
				// use json tag if present as key
				var key string
				if jsonTag := ref.Field().Tag.Get("json"); jsonTag != "" {
					key = jsonTag
				} else {
					key = ref.Field().Name
				}
				errs[key] = err.Error()
			}
		}
	}
	return errs
}
