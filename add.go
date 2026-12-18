package annotate

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/cardinalby/go-annotate/internal/registry"
)

// add adds annotations to the target t in the registry r, after the annotations t already has.
// It panics if an annotation is nil or a pointer, if an annotation implements an optional
// interface with a pointer receiver, if an add hook returns an error, or if an annotation type
// that is not Repeatable would be on t more than once (in this call or with the annotations
// added before). On a panic nothing is stored. Annotations that are not enabled (see
// Conditional) are skipped. Target-kind restrictions are enforced at compile time by the
// parameter types of the public functions.
//
// User code (AnnotationEnabled and the add hooks) runs with no lock held, so it may read the
// registry.
func add(r *registry.Registry, t registry.Target, annotations []any) {
	var stored []any
	for _, annotation := range annotations {
		if annotation == nil {
			panic("nil annotation cannot be added")
		}
		aType := reflect.TypeOf(annotation)
		if aType.Kind() == reflect.Pointer {
			// A stored pointer would let any reader change the annotation for everybody, and
			// GetOne[A] would not find it by its value type.
			panic(fmt.Sprintf("annotation %s is a pointer: pass the annotation by value", aType))
		}
		checkAnnotationType(aType)
		if cond, ok := annotation.(Conditional); ok && !cond.AnnotationEnabled() {
			continue
		}
		// Checked before the hook, so that a repeated annotation reports this error. The check
		// against the stored annotations is repeated by r.Add, under the lock of the registry.
		checkNotRepeated(t, annotation, r.Annotations(t.Key))
		checkNotRepeated(t, annotation, stored)
		if err := callAddHook(annotation, t); err != nil {
			panic(fmt.Sprintf("annotation %s cannot be added to %s: %v", aType, t, err))
		}
		stored = append(stored, annotation)
	}

	// Another goroutine may have added annotations to t while the hooks were running.
	err := r.Add(t, stored, func(existing []any) error {
		for _, annotation := range stored {
			if err := repeatedError(t, annotation, existing); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		panic(err.Error())
	}
}

// checkNotRepeated panics if annotation is not Repeatable and an annotation of its type is in
// others.
func checkNotRepeated(t registry.Target, annotation any, others []any) {
	if err := repeatedError(t, annotation, others); err != nil {
		panic(err.Error())
	}
}

// repeatedError returns an error if annotation is not Repeatable and an annotation of its type
// is in others.
func repeatedError(t registry.Target, annotation any, others []any) error {
	if _, isRepeatable := annotation.(repeatable); isRepeatable {
		return nil
	}
	aType := reflect.TypeOf(annotation)
	for _, other := range others {
		if reflect.TypeOf(other) == aType {
			return fmt.Errorf(
				"annotation %s cannot be added to %s more than once: it is not Repeatable", aType, t)
		}
	}
	return nil
}

// callAddHook calls the add hook that matches the kind of the target, if the annotation
// implements it.
func callAddHook(annotation any, t registry.Target) error {
	switch t.Kind {
	case registry.KindType:
		if hook, ok := annotation.(TypeAddHook); ok {
			return hook.OnAddToType(t.Type)
		}
	case registry.KindField:
		if hook, ok := annotation.(FieldAddHook); ok {
			return hook.OnAddToField(t.Field.Field())
		}
	case registry.KindMethod:
		if hook, ok := annotation.(MethodAddHook); ok {
			return hook.OnAddToMethod(t.Method)
		}
	}
	return nil
}

// optionalInterfaces are the interfaces an annotation may implement to change how it is added.
var optionalInterfaces = []reflect.Type{
	reflect.TypeFor[Conditional](),
	reflect.TypeFor[TypeAddHook](),
	reflect.TypeFor[FieldAddHook](),
	reflect.TypeFor[MethodAddHook](),
}

// checkedTypes holds the annotation types (reflect.Type) that have passed checkAnnotationType.
var checkedTypes sync.Map

// checkAnnotationType panics if the annotation type implements an optional interface only with a
// pointer receiver. Annotations are stored by value, so such a method would never be called and
// the mistake would stay hidden. The result for a type is cached.
func checkAnnotationType(aType reflect.Type) {
	if _, ok := checkedTypes.Load(aType); ok {
		return
	}
	ptrType := reflect.PointerTo(aType)
	for _, iface := range optionalInterfaces {
		if ptrType.Implements(iface) && !aType.Implements(iface) {
			panic(fmt.Sprintf(
				"annotation %s implements %s with a pointer receiver: annotations are stored by value, use a value receiver",
				aType, iface))
		}
	}
	checkedTypes.Store(aType, struct{}{})
}

func sliceOfAny[T any](s []T) []any {
	r := make([]any, len(s))
	for i, v := range s {
		r[i] = v
	}
	return r
}
