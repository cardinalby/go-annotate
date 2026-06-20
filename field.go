package annotate

import (
	"errors"
	"reflect"

	"github.com/cardinalby/go-fieldsx"
)

// Field returns a handle to the struct field referenced by ref, used to annotate it or read
// its annotations. Normally you would use StructFields instead.
// Returns an error if ref is nil.
//
//	ref, _ := fieldsx.ByNameFor[User]("Name")
//	h, _ := annotate.Field(ref)
//	h.Add(MaxLenAnnotation{Max: 36})
func Field(ref fieldsx.Ref) (TargetHandle, error) {
	if ref == nil {
		return nil, errors.New("annotate: nil field ref")
	}
	return fieldHandle{ref: ref}, nil
}

type fieldHandle struct {
	ref fieldsx.Ref
}

func (h fieldHandle) target() target {
	return target{
		key:          h.ref.Key(),
		kind:         TargetKindField,
		restrictType: h.ref.Field().Type,
		desc:         "field " + h.ref.String(),
	}
}

func (h fieldHandle) Add(annotations ...Annotation) {
	globalRegistry.add(h.target(), annotations...)
}

func (h fieldHandle) GetAll() []Annotation {
	return globalRegistry.getAll(h.ref.Key())
}

func (h fieldHandle) GetByReflectType(aType reflect.Type) []Annotation {
	return globalRegistry.getByType(h.ref.Key(), aType)
}
