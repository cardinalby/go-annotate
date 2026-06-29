package annotate

import (
	"reflect"
)

// AnnotationConfig defines the configuration for an annotation behavior.
//
// The Validate* hooks restrict where an annotation may be applied. Each is checked only for its
// own target kind and only when set; a non-nil error makes Add panic (so misuse surfaces in init).
// They are independent of the target-kind markers (FieldAnnotation/TypeAnnotation/MethodAnnotation),
// which enforce the kind itself at compile time: the markers decide which Validate* hook can ever
// run, and the hook then constrains the concrete type/field/signature within that kind.
type AnnotationConfig struct {
	// Repeatable allows multiple instances of the annotation to be applied to the same target.
	Repeatable bool

	// Ignore indicates that the annotation should be ignored during processing. For example, you may
	// set Ignore = !testing.Testing() to ignore an annotation in production code. This way it will not
	// be added to the registry and will not be found by any accessors
	Ignore bool

	// ValidateType, if set, is checked when the annotation is applied to a type; a non-nil error
	// makes Add panic.
	ValidateType func(reflect.Type) error

	// ValidateField, if set, is checked when the annotation is applied to a struct field; a non-nil
	// error makes Add panic. Inspect f.Type for the field's type, f.Name, f.Tag, etc.
	ValidateField func(reflect.StructField) error

	// ValidateMethod, if set, is checked when the annotation is applied to a method; a non-nil error
	// makes Add panic. Inspect m.Type for the signature; its first parameter is the receiver for a
	// concrete method and absent for an interface method (whose m.Func is also invalid).
	ValidateMethod func(reflect.Method) error
}

// Configurable is an interface an annotation type may implement to configure its custom behavior
type Configurable interface {
	// AnnotationConfig will be called and memoized first time the annotation is applied,
	// should not return different values for different instances of the same annotation type
	AnnotationConfig() AnnotationConfig
}

// FieldAnnotation should be embedded in an annotation type to indicate that it can be applied to struct fields.
type FieldAnnotation struct{}

func (FieldAnnotation) canAnnotateField() {}

// fieldAnnotationInterface is satisfied only by embedding FieldAnnotation (the method is unexported,
// so it is sealed to this package and stays out of the embedding type's public API).
type fieldAnnotationInterface interface {
	canAnnotateField()
}

// TypeAnnotation should be embedded in an annotation type to indicate that it can be applied to types.
type TypeAnnotation struct{}

func (TypeAnnotation) canAnnotateType() {}

type typeAnnotationInterface interface {
	canAnnotateType()
}

// MethodAnnotation should be embedded in an annotation type to indicate that it can be applied to methods.
type MethodAnnotation struct{}

func (MethodAnnotation) canAnnotateMethod() {}

type methodAnnotationInterface interface {
	canAnnotateMethod()
}

// Annotation should be embedded into a user annotation struct to be accepted for all targets
// (types, fields, methods).
type Annotation struct {
	TypeAnnotation
	FieldAnnotation
	MethodAnnotation
}

func sliceOfAny[T any](s []T) []any {
	r := make([]any, len(s))
	for i, v := range s {
		r[i] = v
	}
	return r
}
