package annotate_test

import (
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
)

// Tests of FieldsOf. The public functions use the package-global registry, which can not be
// reset, so tests must not share target types.

func TestPublic_FieldsOf(t *testing.T) {
	type FieldsTarget struct {
		Name string
		Age  int
	}

	h := annotate.FieldsOf(func(s *FieldsTarget, f *annotate.Fields) {
		f.Add(&s.Name, DbAnnotation{Table: "name_col"}, StrValidatorAnnotation{MaxLength: 5})
	})

	// the returned target is the target of the struct type, which has no annotations
	requireEqual(t, annotated.Type[FieldsTarget](), h)
	requireLen(t, h.GetAll[any](), 0)

	name := fieldTargetByName[FieldsTarget](t, "Name")
	requireLen(t, name.GetAll[any](), 2)
	db, _ := name.GetOne[DbAnnotation]()
	requireEqual(t, "name_col", db.Table)

	// a different field of the same struct stays empty
	requireLen(t, fieldTargetByName[FieldsTarget](t, "Age").GetAll[any](), 0)

	// FieldsOf may be called again: the annotations are added to the ones the fields have
	annotate.FieldsOf(func(s *FieldsTarget, f *annotate.Fields) {
		f.Add(&s.Age, DbAnnotation{Table: "age_col"})
		f.Add(&s.Name, RoleAnnotation{Role: "x"})
	})
	requireLen(t, fieldTargetByName[FieldsTarget](t, "Age").GetAll[any](), 1)
	requireLen(t, name.GetAll[any](), 3)
	// but a non-Repeatable annotation type only once
	requirePanicsContaining(t, "annotation annotate_test.DbAnnotation cannot be added to field annotate_test.FieldsTarget.Name more than once", func() {
		annotate.FieldsOf(func(s *FieldsTarget, f *annotate.Fields) { f.Add(&s.Name, DbAnnotation{Table: "x"}) })
	})
}

func TestPublic_FieldsOfNestedStructFieldPanics(t *testing.T) {
	type nestedInner struct{ V int }
	type nestedOuter struct {
		In nestedInner
	}
	requirePanicsContaining(t,
		"annotate: field annotate_test.nestedOuter.In.V belongs to the nested struct annotate_test.nestedInner, "+
			"because the field In is not embedded; readers of annotate_test.nestedOuter do not see it: "+
			"annotate V in a FieldsOf call for annotate_test.nestedInner",
		func() {
			annotate.FieldsOf(func(o *nestedOuter, f *annotate.Fields) { f.Add(&o.In.V, DbAnnotation{Table: "x"}) })
		})
	// nothing was stored
	requireLen(t, fieldTargetByName[nestedInner](t, "V").GetAll[any](), 0)
}

func TestPublic_FieldsOfPromotedFieldPanics(t *testing.T) {
	type promBase struct{ ID string }
	type promHolder struct {
		promBase
		Title string
	}
	requirePanicsContaining(t,
		"annotate: field ID is promoted to annotate_test.promHolder from the embedded annotate_test.promBase; "+
			"FieldsOf annotates only the fields that the struct declares: annotate ID in a FieldsOf call for annotate_test.promBase",
		func() {
			annotate.FieldsOf(func(h *promHolder, f *annotate.Fields) { f.Add(&h.ID, DbAnnotation{Table: "x"}) })
		})
	requireLen(t, fieldTargetByName[promBase](t, "ID").GetAll[any](), 0)

	// annotated in its own struct, the field is seen through the embedding struct
	annotate.FieldsOf(func(b *promBase, f *annotate.Fields) { f.Add(&b.ID, DbAnnotation{Table: "id"}) })
	holder := reflect.TypeFor[promHolder]()
	n := 0
	for _, field := range reflect.VisibleFields(holder) {
		target, ok := annotated.ReflectField(holder, field)
		requireEqual(t, true, ok)
		for _, db := range target.GetAll[DbAnnotation]() {
			n++
			requireEqual(t, "ID", field.Name)
			requireEqual(t, "id", db.Table)
		}
	}
	requireEqual(t, 1, n)
	// the message of a repeated annotation names the declaring struct
	requirePanicsContaining(t, "cannot be added to field annotate_test.promBase.ID more than once", func() {
		annotate.FieldsOf(func(b *promBase, f *annotate.Fields) { f.Add(&b.ID, DbAnnotation{Table: "x"}) })
	})
}

// fieldsAsVar is annotated in a package-level variable initializer, without an init function.
type fieldsAsVar struct{ Title string }

var _ = annotate.FieldsOf(func(s *fieldsAsVar, f *annotate.Fields) {
	f.Add(&s.Title, DbAnnotation{Table: "title_col"})
})

func TestPublic_FieldsOfInVarInitializer(t *testing.T) {
	db, ok := fieldTargetByName[fieldsAsVar](t, "Title").GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "title_col", db.Table)
}

func TestPublic_FieldsOfFieldPointerNotOfProbePanics(t *testing.T) {
	type PtrPanic struct{ Name string }
	var foreign string
	requirePanicsContaining(t, "not found", func() {
		annotate.FieldsOf(func(s *PtrPanic, f *annotate.Fields) {
			f.Add(&foreign, DbAnnotation{Table: "x"})
		})
	})
	var other PtrPanic
	requirePanicsContaining(t, "not found", func() {
		annotate.FieldsOf(func(s *PtrPanic, f *annotate.Fields) {
			f.Add(&other.Name, DbAnnotation{Table: "x"})
		})
	})
}

func TestPublic_FieldsOfNeedsStructType(t *testing.T) {
	type notStruct int
	type isStruct struct{ X int }
	requirePanicsContaining(t, "annotate: FieldsOf needs a struct type", func() {
		annotate.FieldsOf(func(s *notStruct, f *annotate.Fields) {})
	})
	requirePanicsContaining(t, "annotate: FieldsOf needs a struct type", func() {
		annotate.FieldsOf(func(s **isStruct, f *annotate.Fields) {})
	})
}

func TestPublic_FieldRepeatable(t *testing.T) {
	type RepeatableField struct{ Role string }
	annotate.FieldsOf(func(s *RepeatableField, f *annotate.Fields) {
		f.Add(&s.Role, RoleAnnotation{Role: "admin"}, RoleAnnotation{Role: "auditor"})
	})

	roles := fieldTargetByName[RepeatableField](t, "Role").GetAll[RoleAnnotation]()
	requireLen(t, roles, 2)
	requireEqual(t, "admin", roles[0].Role)
	requireEqual(t, "auditor", roles[1].Role)
}

func TestPublic_FieldIgnoredNotStored(t *testing.T) {
	type IgnoredField struct{ Name string }
	annotate.FieldsOf(func(s *IgnoredField, f *annotate.Fields) {
		f.Add(&s.Name, IgnoredAnnotation{Note: "x"}, DbAnnotation{Table: "kept"})
	})

	h := fieldTargetByName[IgnoredField](t, "Name")
	requireLen(t, h.GetAll[any](), 1)
	requireLen(t, h.GetAll[IgnoredAnnotation](), 0)
}

func TestPublic_FieldRestrictToFieldType(t *testing.T) {
	type RestrictField struct {
		Name string
		Age  int
	}
	// allowed: the field's type is string
	requireNotPanics(t, func() {
		annotate.FieldsOf(func(s *RestrictField, f *annotate.Fields) { f.Add(&s.Name, StringFieldAnnotation{}) })
	})
	requireLen(t, fieldTargetByName[RestrictField](t, "Name").GetAll[StringFieldAnnotation](), 1)

	// rejected: the field's type is int, not string
	requirePanicsContaining(t, "cannot be added to field annotate_test.RestrictField.Age: field type int is not string", func() {
		annotate.FieldsOf(func(s *RestrictField, f *annotate.Fields) { f.Add(&s.Age, StringFieldAnnotation{}) })
	})
	requireLen(t, fieldTargetByName[RestrictField](t, "Age").GetAll[any](), 0)
}

// FieldRecordingAnnotation records the fields it was added to.
type FieldRecordingAnnotation struct{ annotate.FieldAnnotation }

var recordedFields []reflect.StructField

func (FieldRecordingAnnotation) OnAddToField(f reflect.StructField) error {
	recordedFields = append(recordedFields, f)
	return nil
}

func TestPublic_FieldAddHookGetsFieldOfStruct(t *testing.T) {
	type hooked struct {
		Skip int
		V    int
	}
	recordedFields = nil
	annotate.FieldsOf(func(s *hooked, f *annotate.Fields) { f.Add(&s.V, FieldRecordingAnnotation{}) })

	requireLen(t, recordedFields, 1)
	got := recordedFields[0]
	requireEqual(t, "V", got.Name)
	requireLen(t, got.Index, 1)
	requireEqual(t, 1, got.Index[0])
}

// ---------------------------------------------------------------------------
// The exported marker interfaces let user code name and compose annotation sets
// ---------------------------------------------------------------------------

// emailRules is a composed annotation: a reusable set of field annotations.
func emailRules() []annotate.AnyFieldAnnotation {
	return []annotate.AnyFieldAnnotation{
		StrValidatorAnnotation{MaxLength: 254},
		RoleAnnotation{Role: "pii"},
	}
}

// annotateColumn is a user wrapper that forwards extra annotations.
func annotateColumn[F any](f *annotate.Fields, fieldPtr *F, column string, extra ...annotate.AnyFieldAnnotation) {
	f.Add(fieldPtr, append([]annotate.AnyFieldAnnotation{DbAnnotation{Table: column}}, extra...)...)
}

func TestPublic_ComposedAnnotationSets(t *testing.T) {
	type Composed struct {
		Email  string
		Backup string
	}
	annotate.FieldsOf(func(c *Composed, f *annotate.Fields) {
		f.Add(&c.Email, emailRules()...)
		annotateColumn(f, &c.Backup, "backup_email", emailRules()...)
	})

	requireLen(t, fieldTargetByName[Composed](t, "Email").GetAll[any](), 2)

	backup := fieldTargetByName[Composed](t, "Backup")
	requireLen(t, backup.GetAll[any](), 3)
	db, _ := backup.GetOne[DbAnnotation]()
	requireEqual(t, "backup_email", db.Table)

	var typeSet []annotate.AnyTypeAnnotation = []annotate.AnyTypeAnnotation{DbAnnotation{Table: "composed"}}
	annotate.Type[Composed](typeSet...)
	var methodSet []annotate.AnyMethodAnnotation = []annotate.AnyMethodAnnotation{MethodOnlyAnnotation{}}
	annotate.Method(composedSvc.Run, methodSet...)
	requireLen(t, annotated.Method(composedSvc.Run).GetAll[MethodOnlyAnnotation](), 1)
}

type composedSvc struct{}

func (composedSvc) Run() {}
