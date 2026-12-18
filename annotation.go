package annotate

import (
	"reflect"
)

// TypeAnnotation is embedded in an annotation type to allow it on types.
//
//	type TableAnnotation struct {
//		annotate.TypeAnnotation
//		Name string
//	}
type TypeAnnotation struct{}

func (TypeAnnotation) canAnnotateType() {}

// FieldAnnotation is embedded in an annotation type to allow it on struct fields.
type FieldAnnotation struct{}

func (FieldAnnotation) canAnnotateField() {}

// MethodAnnotation is embedded in an annotation type to allow it on methods.
type MethodAnnotation struct{}

func (MethodAnnotation) canAnnotateMethod() {}

// Annotation is embedded in an annotation type to allow it on all targets (types, fields and
// methods).
type Annotation struct {
	TypeAnnotation
	FieldAnnotation
	MethodAnnotation
}

// AnyTypeAnnotation is any annotation that can be added to a type. The only way to implement it
// is to embed TypeAnnotation (or Annotation).
type AnyTypeAnnotation interface {
	canAnnotateType()
}

// AnyFieldAnnotation is any annotation that can be added to a struct field. The only way to
// implement it is to embed FieldAnnotation (or Annotation).
//
// Use it to name a set of field annotations in your own code:
//
//	func Email() []annotate.AnyFieldAnnotation {
//		return []annotate.AnyFieldAnnotation{Required(), MaxLen(254)}
//	}
//
//	a.Field(&u.Email, Email()...)
type AnyFieldAnnotation interface {
	canAnnotateField()
}

// AnyMethodAnnotation is any annotation that can be added to a method. The only way to implement
// it is to embed MethodAnnotation (or Annotation).
type AnyMethodAnnotation interface {
	canAnnotateMethod()
}

// Repeatable is embedded in an annotation type to allow several annotations of this type on one
// target. Without it, a second annotation of the same type on one target panics, also when it is
// added by another call (for example by another package).
//
//	type IndexAnnotation struct {
//		annotate.FieldAnnotation
//		annotate.Repeatable
//		Name string
//	}
type Repeatable struct{}

func (Repeatable) isRepeatable() {}

// repeatable is implemented by the annotation types that embed Repeatable.
type repeatable interface {
	isRepeatable()
}

// Conditional is an optional interface of an annotation. An annotation whose AnnotationEnabled
// returns false is skipped: it is not stored, its hooks are not called, no read function finds
// it, and it does not count for the Repeatable rule. Implement it with a value receiver.
//
//	// TraceAnnotation works only in tests
//	func (TraceAnnotation) AnnotationEnabled() bool { return testing.Testing() }
type Conditional interface {
	// AnnotationEnabled is called once for each annotation that is added.
	AnnotationEnabled() bool
}

// TypeAddHook is an optional interface of an annotation: see "Add hooks" in the package
// documentation.
type TypeAddHook interface {
	// OnAddToType is called when the annotation is added to the type t. A pointer type is never
	// passed: *T is the same target as T.
	OnAddToType(t reflect.Type) error
}

// FieldAddHook is an optional interface of an annotation: see "Add hooks" in the package
// documentation.
type FieldAddHook interface {
	// OnAddToField is called when the annotation is added to the struct field f. f is the field
	// of the struct that declares it, also when it was referenced through an outer struct.
	OnAddToField(f reflect.StructField) error
}

// MethodAddHook is an optional interface of an annotation: see "Add hooks" in the package
// documentation.
type MethodAddHook interface {
	// OnAddToMethod is called when the annotation is added to the method m. m is the method of
	// the type that declares it, also when it was referenced as a promoted method (see
	// annotated.MethodTarget). For an interface method m.Func is invalid and m.Type has no
	// receiver parameter.
	OnAddToMethod(m reflect.Method) error
}
