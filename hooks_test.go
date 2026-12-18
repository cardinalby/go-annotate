package annotate_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/internal/registry"
)

// Tests of the optional add hooks: OnAddToType, OnAddToField, OnAddToMethod.

// LimitAnnotation checks its own value against the field: the hook is called for each instance.
type LimitAnnotation struct {
	annotate.FieldAnnotation
	Max int64
}

func (a LimitAnnotation) OnAddToField(f reflect.StructField) error {
	if !f.Type.ConvertibleTo(reflect.TypeFor[int64]()) || f.Type.Kind() == reflect.String {
		return fmt.Errorf("field type %s is not an integer", f.Type)
	}
	if f.Type.OverflowInt(a.Max) {
		return fmt.Errorf("limit %d does not fit %s", a.Max, f.Type)
	}
	return nil
}

func TestPublic_AddHookSeesEachInstance(t *testing.T) {
	type Limits struct {
		Small int8
		Big   int64
		Name  string
	}
	// The first use of the annotation type is valid. The following ones must still be checked
	// with their own values.
	requireNotPanics(t, func() {
		annotate.Struct(func(l *Limits, a *annotate.StructAnnotator) { a.Field(&l.Big, LimitAnnotation{Max: 1000}) })
	})
	requirePanicsContaining(t, "limit 1000 does not fit int8", func() {
		annotate.Struct(func(l *Limits, a *annotate.StructAnnotator) { a.Field(&l.Small, LimitAnnotation{Max: 1000}) })
	})
	requirePanicsContaining(t, "cannot be added to field annotate_test.Limits.Name: field type string is not an integer", func() {
		annotate.Struct(func(l *Limits, a *annotate.StructAnnotator) { a.Field(&l.Name, LimitAnnotation{Max: 1}) })
	})
	// a rejected add stores nothing: the field can be annotated correctly afterwards
	requireNotPanics(t, func() {
		annotate.Struct(func(l *Limits, a *annotate.StructAnnotator) { a.Field(&l.Small, LimitAnnotation{Max: 100}) })
	})
	limit, ok := fieldTargetByName[Limits](t, "Small").GetOne[LimitAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, int64(100), limit.Max)
}

// AllHooksAnnotation implements every hook and records which ones were called.
type AllHooksAnnotation struct {
	annotate.Annotation
	calls *[]string
}

func (a AllHooksAnnotation) OnAddToType(t reflect.Type) error {
	*a.calls = append(*a.calls, "type "+t.Name())
	return nil
}

func (a AllHooksAnnotation) OnAddToField(f reflect.StructField) error {
	*a.calls = append(*a.calls, "field "+f.Name)
	return nil
}

func (a AllHooksAnnotation) OnAddToMethod(m reflect.Method) error {
	*a.calls = append(*a.calls, "method "+m.Name)
	return nil
}

type hooksSvc struct{}

func (hooksSvc) Run() {}

func TestPublic_OnlyTheHookOfTheTargetKindIsCalled(t *testing.T) {
	type HookKinds struct{ Name string }
	var calls []string
	ann := AllHooksAnnotation{calls: &calls}

	annotate.Struct(func(h *HookKinds, a *annotate.StructAnnotator) {
		a.Type(ann)
		a.Field(&h.Name, ann)
	})
	annotate.Method(hooksSvc.Run, ann)

	requireEqual(t, "[type HookKinds field Name method Run]", fmt.Sprint(calls))
}

// IgnoredWithHookAnnotation is ignored, so its hook must not run.
type IgnoredWithHookAnnotation struct{ annotate.Annotation }

func (IgnoredWithHookAnnotation) AnnotationEnabled() bool { return false }

func (IgnoredWithHookAnnotation) OnAddToType(reflect.Type) error {
	return fmt.Errorf("the hook of an ignored annotation was called")
}

func TestAddHook_NotCalledForIgnoredAnnotation(t *testing.T) {
	r := registry.New()
	requireNotPanics(t, func() { addType[User](r, IgnoredWithHookAnnotation{}) })
	requireLen(t, allOfType[User](r), 0)
}

// PtrHookAnnotation implements a hook with a pointer receiver by mistake.
type PtrHookAnnotation struct{ annotate.Annotation }

func (*PtrHookAnnotation) OnAddToType(reflect.Type) error { return nil }

// PtrConditionalAnnotation implements Conditional with a pointer receiver by mistake.
type PtrConditionalAnnotation struct{ annotate.Annotation }

func (*PtrConditionalAnnotation) AnnotationEnabled() bool { return false }

func TestAdd_OptionalInterfaceWithPointerReceiverPanics(t *testing.T) {
	r := registry.New()
	requirePanicsContaining(t, "implements annotate.TypeAddHook with a pointer receiver", func() {
		addType[User](r, PtrHookAnnotation{})
	})
	requirePanicsContaining(t, "implements annotate.Conditional with a pointer receiver", func() {
		addType[User](r, PtrConditionalAnnotation{})
	})
	// PtrValidatorAnnotation has a pointer-receiver method of a user interface: that is allowed
	requireNotPanics(t, func() { addType[User](r, PtrValidatorAnnotation{Min: 1}) })
}
