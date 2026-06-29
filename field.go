package annotate

import (
	"reflect"
	"strings"

	"github.com/cardinalby/go-fieldsx"
)

type FieldHandle interface {
	TargetHandle
	Add(annotation ...fieldAnnotationInterface)
}

// Field returns a handle to the struct field referenced by ref, used to read
// its annotations (you can also add annotations, but normally you would use FieldsOf instead)
//
//	 refs, _ := fieldsx.Refs(userReflectType)
//	 for ref := range refs {
//			annotations := Get[MyAnnotation](annotate.Field(ref))
//	 }
func Field(ref fieldsx.Ref) FieldHandle {
	return fieldHandle{ref: ref}
}

type fieldHandle struct {
	ref fieldsx.Ref
}

func (h fieldHandle) target() target {
	field := h.ref.Field()
	return target{
		key:   h.ref.Key(),
		field: &field,
		desc:  h.desc(),
	}
}

// desc renders the target as the dotted field path, e.g. `field models.Outer.In.B` for a nested
// field, walking the Ref chain so every step's name is shown rather than the index path.
func (h fieldHandle) desc() string {
	var sb strings.Builder
	sb.WriteString("field ")
	sb.WriteString(h.ref.StructType().String())
	for _, step := range h.ref.Unnest() {
		sb.WriteByte('.')
		sb.WriteString(step.Field().Name)
	}
	return sb.String()
}

func (h fieldHandle) Add(annotations ...fieldAnnotationInterface) {
	globalRegistry.add(h.target(), sliceOfAny(annotations))
}

func (h fieldHandle) GetAll() []any {
	return globalRegistry.getAll(h.ref.Key())
}

func (h fieldHandle) GetByReflectType(aType reflect.Type) []any {
	return globalRegistry.getByType(h.ref.Key(), aType)
}
