package annotate

import (
	"reflect"

	"cardinalby/go-annotate/internal/reflectx"
)

type AnnotationTarget byte

const (
	AnnotationTargetAny AnnotationTarget = 0
	// AnnotationTargetType identifies a type (e.g. a struct or interface) as an annotation target.
	AnnotationTargetType AnnotationTarget = 1 << iota
	// AnnotationTargetField identifies a struct field as an annotation target.
	AnnotationTargetField
)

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
	RestrictToTargets AnnotationTarget

	// RestrictToTypes restricts the annotation to be applied only to certain types or field types.
	// The check will pass if target's type is the same as one of the specified types or implements one of
	// the specified interfaces.
	// The lib will panic if the annotation is applied to an unsupported type.
	// Empty value means no restrictions (annotation can be applied to any type)
	RestrictToTypes []reflect.Type
}

func (p AnnotationConfig) isTargetAllowed(target AnnotationTarget) bool {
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

// ConfigurableAnnotation can be implemented by annotation type to customize its behavior
type ConfigurableAnnotation interface {
	// AnnotationConfig will be called and memoized first time the annotation is applied,
	// should not return different values for different instances of the same annotation type
	AnnotationConfig() AnnotationConfig
}
