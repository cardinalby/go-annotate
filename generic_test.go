package annotate_test

import (
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
)

// genHooked is a generic struct for the tests of add hooks on generic types.
type genHooked[T any] struct {
	V    T
	Name string
}

func TestPublic_GenericAddHookSeesInstantiationOfTheCall(t *testing.T) {
	// the hook of StringFieldAnnotation accepts only string fields: V is an int in genHooked[int]
	requirePanicsContaining(t,
		"annotation annotate_test.StringFieldAnnotation cannot be added to field annotate_test.genHooked[int].V "+
			"(the same target for all instantiations of annotate_test.genHooked): field type int is not string",
		func() {
			annotate.FieldsOf(func(h *genHooked[int], f *annotate.Fields) {
				f.Add(&h.V, StringFieldAnnotation{})
			})
		})
	requireLen(t, annotated.Field(fieldRef[genHooked[string]](t, "V")).GetAll[any](), 0)

	annotate.FieldsOf(func(h *genHooked[string], f *annotate.Fields) {
		f.Add(&h.V, StringFieldAnnotation{})
	})
	// Like a struct tag, the annotation is on V of every instantiation, also where V is not a
	// string: the hook checked only genHooked[string].
	requireLen(t, annotated.Field(fieldRef[genHooked[int]](t, "V")).GetAll[StringFieldAnnotation](), 1)
}
