package annotated

import (
	"iter"

	"github.com/cardinalby/go-annotate/internal/registry"
)

// IterateTypesWith returns an iterator over the types that have an annotation of type A (or, if
// A is an interface, an annotation that implements it), together with that annotation. A type
// with several such annotations is yielded once for each of them. IterateTypesWith[any] yields
// every annotation of every annotated type.
//
// The order is stable: types in the order of their first annotation, annotations in the order in
// which they were added. Only what was added before the iteration starts is yielded, so use it
// after all init functions have run (from main or later).
//
//	for t, table := range annotated.IterateTypesWith[orm.TableAnnotation]() {
//		migrate(t.Type(), table.Name)
//	}
func IterateTypesWith[A any]() iter.Seq2[TypeTarget, A] {
	return targetsWith[A](registry.KindType, func(t registry.Target) TypeTarget {
		return TypeTarget{t: t.Type}
	})
}

// IterateFieldsWith returns an iterator over the struct fields that have an annotation of type A
// (or, if A is an interface, an annotation that implements it), together with that annotation.
// See IterateTypesWith for the order and the other rules. For the fields of one struct type use
// TypeTarget.IterateFieldsWith.
//
//	for f, col := range annotated.IterateFieldsWith[orm.ColumnAnnotation]() {
//		fmt.Println(f.StructType(), f.Field().Name, col.Name)
//	}
func IterateFieldsWith[A any]() iter.Seq2[FieldTarget, A] {
	return targetsWith[A](registry.KindField, func(t registry.Target) FieldTarget {
		return FieldTarget{ref: t.Field}
	})
}

// IterateMethodsWith returns an iterator over the methods that have an annotation of type A (or,
// if A is an interface, an annotation that implements it), together with that annotation.
// See IterateTypesWith for the order and the other rules. A yielded target is the method of the
// type that declares it (see MethodTarget). To find the methods of one type, as they are called
// on that type, use TypeTarget.IterateMethodsWith.
//
//	for m, route := range annotated.IterateMethodsWith[RouteAnnotation]() {
//		fmt.Println(m.Recv(), m.Method().Name, route.Path)
//	}
func IterateMethodsWith[A any]() iter.Seq2[MethodTarget, A] {
	return targetsWith[A](registry.KindMethod, func(t registry.Target) MethodTarget {
		return MethodTarget{recv: t.Recv, method: t.Method}
	})
}

// targetsWith iterates the global registry targets of the kind and yields each of their
// annotations that is of type A, with the target converted by toPublic.
func targetsWith[A any, T any](kind registry.Kind, toPublic func(registry.Target) T) iter.Seq2[T, A] {
	return func(yield func(T, A) bool) {
		for t, a := range registry.TargetsWith[A](registry.Global, kind) {
			if !yield(toPublic(t), a) {
				return
			}
		}
	}
}
