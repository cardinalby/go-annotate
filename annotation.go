package annotate

import (
	"reflect"

	"cardinalby/go-annotate/internal/reflectx"
)

// TargetKind is a bit mask identifying the kind(s) of target an annotation may be applied to
// (see AnnotationConfig.RestrictToTargets).
type TargetKind byte

const (
	// TargetKindAny is the zero value, imposing no target-kind restriction.
	TargetKindAny TargetKind = 0
	// TargetKindType identifies a type (e.g. a struct or interface) as an annotation target.
	TargetKindType TargetKind = 1 << iota
	// TargetKindField identifies a struct field as an annotation target.
	TargetKindField
	// TargetKindMethod identifies a method as an annotation target.
	TargetKindMethod
)

// AnnotationConfig defines the configuration for an annotation behavior.
type AnnotationConfig struct {
	// Repeatable allows multiple instances of the annotation to be applied to the same target (type or field)
	Repeatable bool

	// Ignore indicates that the annotation should be ignored during processing. For example, you may
	// set Ignore = !testing.Testing() to ignore an annotation in production code. This way it will not
	// be added to the registry and will not be found by any accessors
	Ignore bool

	// RestrictToTargets is a bit mask that restricts the annotation to be applied only to certain target kinds
	// (type or field). The lib will panic if the annotation is applied to an unsupported target.
	// Empty value means no restrictions (annotation can be applied to any target kind)
	RestrictToTargets TargetKind

	// RestrictToTypes restricts the annotation to be applied only to certain types or field types.
	// The checked type is the target type itself for a type annotation, and the field's type for a
	// field annotation. The check passes if that type is the same as one of the specified types or
	// implements one of the specified interfaces.
	// The lib will panic if the annotation is applied to an unsupported type.
	// Empty value means no restrictions (annotation can be applied to any type)
	RestrictToTypes []reflect.Type

	// ValidateMethod, if set, is checked only when the annotation is applied to a method; a non-nil
	// error makes Add panic. Inspect m.Type for the signature; its first parameter is the receiver
	// for a concrete method and absent for an interface method (whose m.Func is also invalid).
	ValidateMethod func(reflect.Method) error
}

// String returns the lower-case name of a single target kind ("type" or "field").
func (k TargetKind) String() string {
	switch k {
	case TargetKindType:
		return "type"
	case TargetKindField:
		return "field"
	case TargetKindMethod:
		return "method"
	default:
		return "target"
	}
}

func (p AnnotationConfig) isTargetAllowed(target TargetKind) bool {
	return p.RestrictToTargets == 0 || (p.RestrictToTargets&target) != 0
}

func (p AnnotationConfig) isTargetTypeAllowed(targetType reflect.Type) bool {
	if len(p.RestrictToTypes) == 0 {
		return true
	}
	for _, rtt := range p.RestrictToTypes {
		if reflectx.TypeIs(targetType, rtt) {
			return true
		}
	}
	return false
}

// Annotation is an interface that should be implemented by all annotations
type Annotation interface {
	// AnnotationConfig will be called and memoized first time the annotation is applied,
	// should not return different values for different instances of the same annotation type
	AnnotationConfig() AnnotationConfig
}

// DefaultAnnotation can be embedded into a user annotation struct to provide a default implementation
// of the Annotation interface
type DefaultAnnotation struct{}

func (DefaultAnnotation) AnnotationConfig() AnnotationConfig {
	return AnnotationConfig{}
}
