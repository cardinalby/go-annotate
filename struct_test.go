package annotate_test

import (
	"io"
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
)

// Dedicated types per test area: the public functions use the package-global registry, which can
// not be reset, so tests must not share target types.

// ---------------------------------------------------------------------------
// Struct: a struct type and its fields annotated in one place
// ---------------------------------------------------------------------------

func TestPublic_Struct(t *testing.T) {
	type address struct {
		City string
		Zip  string
	}
	type StructTarget struct {
		Name    string
		Age     int
		Address address
	}

	h := annotate.Struct(func(s *StructTarget, a *annotate.StructAnnotator) {
		a.Type(DbAnnotation{Table: "struct_target"})
		a.Field(&s.Name, DbAnnotation{Table: "name_col"}, StrValidatorAnnotation{MaxLength: 5})
	})

	// the returned target is the target of the struct type
	requireEqual(t, annotated.Type[StructTarget](), h)
	db, ok := h.GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "struct_target", db.Table)
	db, _ = annotated.Type[StructTarget]().GetOne[DbAnnotation]()
	requireEqual(t, "struct_target", db.Table)

	name := fieldTargetByName[StructTarget](t, "Name")
	requireLen(t, name.GetAll[any](), 2)
	db, _ = name.GetOne[DbAnnotation]()
	requireEqual(t, "name_col", db.Table)

	// a different field of the same struct stays empty
	requireLen(t, fieldTargetByName[StructTarget](t, "Age").GetAll[any](), 0)

	// a field of a nested struct is not a field of StructTarget: annotate it in its own struct
	requirePanicsContaining(t,
		"annotate: field annotate_test.StructTarget.Address.City belongs to the nested struct annotate_test.address",
		func() {
			annotate.Struct(func(s *StructTarget, a *annotate.StructAnnotator) {
				a.Field(&s.Address.City, DbAnnotation{Table: "city_col"})
			})
		})
	requireLen(t, fieldTargetByName[address](t, "City").GetAll[any](), 0)

	// Struct may be called again: the annotations are added to the ones the targets have
	annotate.Struct(func(s *StructTarget, a *annotate.StructAnnotator) {
		a.Type(HttpAnnotation{Path: "/"})
		a.Field(&s.Age, DbAnnotation{Table: "age_col"})
		a.Field(&s.Name, RoleAnnotation{Role: "x"})
	})
	requireLen(t, h.GetAll[any](), 2)
	requireLen(t, fieldTargetByName[StructTarget](t, "Age").GetAll[any](), 1)
	requireLen(t, name.GetAll[any](), 3)
	// but a non-Repeatable annotation type only once
	requirePanicsContaining(t, "cannot be added to field annotate_test.StructTarget.Name more than once", func() {
		annotate.Struct(func(s *StructTarget, a *annotate.StructAnnotator) { a.Field(&s.Name, DbAnnotation{Table: "x"}) })
	})
	requirePanicsContaining(t, "cannot be added to type annotate_test.StructTarget more than once", func() {
		annotate.Struct(func(s *StructTarget, a *annotate.StructAnnotator) { a.Type(DbAnnotation{Table: "x"}) })
	})
}

func TestPublic_StructPromotedFieldPanics(t *testing.T) {
	type promBase struct{ ID string }
	type promHolder struct {
		promBase
		Title string
	}
	requirePanicsContaining(t,
		"annotate: field ID is promoted to annotate_test.promHolder from the embedded annotate_test.promBase; "+
			"a Struct call annotates only the fields that the struct declares: annotate ID as a field of annotate_test.promBase",
		func() {
			annotate.Struct(func(h *promHolder, a *annotate.StructAnnotator) { a.Field(&h.ID, DbAnnotation{Table: "x"}) })
		})
	requireLen(t, fieldTargetByName[promBase](t, "ID").GetAll[any](), 0)

	// annotated in its own struct, the field is seen through the embedding struct
	annotate.Struct(func(b *promBase, a *annotate.StructAnnotator) { a.Field(&b.ID, DbAnnotation{Table: "id"}) })
	n := 0
	for f, db := range annotated.Type[promHolder]().IterateFieldsWith[DbAnnotation]() {
		n++
		requireEqual(t, "ID", f.Name)
		requireEqual(t, "id", db.Table)
	}
	requireEqual(t, 1, n)
}

// structAsVar is annotated in a package-level variable initializer, without an init function.
type structAsVar struct{ Title string }

var _ = annotate.Struct(func(s *structAsVar, a *annotate.StructAnnotator) {
	a.Field(&s.Title, DbAnnotation{Table: "title_col"})
})

func TestPublic_StructInVarInitializer(t *testing.T) {
	db, ok := fieldTargetByName[structAsVar](t, "Title").GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "title_col", db.Table)
}

func TestPublic_StructFieldPointerNotOfProbePanics(t *testing.T) {
	type PtrPanic struct{ Name string }
	var foreign string
	requirePanicsContaining(t, "not found", func() {
		annotate.Struct(func(s *PtrPanic, a *annotate.StructAnnotator) {
			a.Field(&foreign, DbAnnotation{Table: "x"})
		})
	})
	var other PtrPanic
	requirePanicsContaining(t, "not found", func() {
		annotate.Struct(func(s *PtrPanic, a *annotate.StructAnnotator) {
			a.Field(&other.Name, DbAnnotation{Table: "x"})
		})
	})
}

func TestPublic_StructNeedsStructType(t *testing.T) {
	type notStruct int
	type isStruct struct{ X int }
	requirePanicsContaining(t, "needs a struct type", func() {
		annotate.Struct(func(s *notStruct, a *annotate.StructAnnotator) {})
	})
	requirePanicsContaining(t, "needs a struct type", func() {
		annotate.Struct(func(s **isStruct, a *annotate.StructAnnotator) {})
	})
}

// ---------------------------------------------------------------------------
// Struct: methods of the struct annotated in the same Struct call
// ---------------------------------------------------------------------------

// specSvcBase is embedded in specSvc: its methods are promoted to specSvc.
type specSvcBase struct{ pad int }

func (specSvcBase) Touch() string  { return "" } // value receiver
func (*specSvcBase) Flush() string { return "" } // pointer receiver

type specSvc struct {
	Name string
	specSvcBase
}

func (specSvc) Save() string      { return "" }  // value receiver
func (specSvc) Load() string      { return "" }  // value receiver
func (*specSvc) Delete() string   { return "" }  // pointer receiver
func (specSvc) Find(id int) error { return nil } // takes an argument
func (specSvc) Untouched() string { return "" }  // never annotated

// specSvcOther is not the struct of the Struct call in the tests below.
type specSvcOther struct{ Name string }

func (specSvcOther) Save() string    { return "" }
func (*specSvcOther) Delete() string { return "" }

func TestPublic_StructMethod(t *testing.T) {
	annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) {
		a.Type(DbAnnotation{Table: "spec_svc"})
		a.Field(&s.Name, DbAnnotation{Table: "name_col"})
		// value receiver
		a.Method(specSvc.Save, DbAnnotation{Table: "save"}, MethodOnlyAnnotation{})
		// pointer receiver
		a.Method((*specSvc).Delete, DbAnnotation{Table: "delete"})
		// value-receiver method written with the pointer type
		a.Method((*specSvc).Load, DbAnnotation{Table: "load"})
	})

	save := annotated.Method(specSvc.Save)
	requireLen(t, save.GetAll[any](), 2)
	db, ok := save.GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "save", db.Table)
	requireEqual(t, reflect.TypeFor[specSvc](), save.Recv())

	del := annotated.Method((*specSvc).Delete)
	db, ok = del.GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "delete", db.Table)
	requireEqual(t, reflect.TypeFor[*specSvc](), del.Recv())

	// the same target as annotated.Method(specSvc.Load) and ReflectMethod
	db, ok = annotated.Method(specSvc.Load).GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "load", db.Table)
	db, _ = mustReflectMethod(t, reflect.TypeFor[specSvc](), "Load").GetOne[DbAnnotation]()
	requireEqual(t, "load", db.Table)

	// other methods, the type and the field are separate targets
	requireLen(t, annotated.Method(specSvc.Untouched).GetAll[any](), 0)
	requireLen(t, annotated.Type[specSvc]().GetAll[any](), 1)
	requireLen(t, fieldTargetByName[specSvc](t, "Name").GetAll[any](), 1)

	// the same rules as the function Method: a non-Repeatable annotation type only once
	requirePanicsContaining(t, "cannot be added to method annotate_test.specSvc.Save more than once", func() {
		annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) { a.Method(specSvc.Save, DbAnnotation{Table: "x"}) })
	})
	requirePanicsContaining(t, "cannot be added to method annotate_test.specSvc.Save more than once", func() {
		annotate.Method(specSvc.Save, DbAnnotation{Table: "x"})
	})
}

func TestPublic_StructMethodOfOtherTypePanics(t *testing.T) {
	requirePanicsContaining(t,
		"annotate: method Save has receiver annotate_test.specSvcOther, but this Struct call is for annotate_test.specSvc",
		func() {
			annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) { a.Method(specSvcOther.Save, DbAnnotation{Table: "x"}) })
		})
	requirePanicsContaining(t,
		"annotate: method Delete has receiver *annotate_test.specSvcOther, but this Struct call is for annotate_test.specSvc",
		func() {
			annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) {
				a.Method((*specSvcOther).Delete, DbAnnotation{Table: "x"})
			})
		})
	// the embedded type that declares a promoted method is also another type
	requirePanicsContaining(t,
		"annotate: method Touch has receiver annotate_test.specSvcBase, but this Struct call is for annotate_test.specSvc",
		func() {
			annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) { a.Method(specSvcBase.Touch, DbAnnotation{Table: "x"}) })
		})
	// an interface method
	requirePanicsContaining(t,
		"annotate: method Find has receiver annotate_test.Repository, but this Struct call is for annotate_test.specSvc",
		func() {
			annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) { a.Method(Repository.Find, HttpAnnotation{Path: "/"}) })
		})

	// nothing was stored
	requireLen(t, annotated.Method(specSvcOther.Save).GetAll[any](), 0)
	requireLen(t, annotated.Method((*specSvcOther).Delete).GetAll[any](), 0)
	requireLen(t, annotated.Method(Repository.Find).GetAll[HttpAnnotation](), 0)
}

func TestPublic_StructMethodNotMethodExprPanics(t *testing.T) {
	plain := func(specSvc) {}
	requirePanicsContaining(t, "is not a method", func() {
		annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) { a.Method(plain, DbAnnotation{Table: "x"}) })
	})
	// a bound method value
	requirePanicsContaining(t, "bound value", func() {
		annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) { a.Method(s.Save, DbAnnotation{Table: "x"}) })
	})
	requirePanicsContaining(t, "expected a method expression", func() {
		annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) { a.Method("Save", DbAnnotation{Table: "x"}) })
	})
}

func TestPublic_StructMethodPromotedPanics(t *testing.T) {
	requirePanicsContaining(t,
		"annotate: method Touch is promoted to annotate_test.specSvc from the embedded annotate_test.specSvcBase; "+
			"a Struct call annotates only the methods that the struct declares: "+
			"annotate Touch as a method of annotate_test.specSvcBase",
		func() {
			annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) { a.Method(specSvc.Touch, DbAnnotation{Table: "x"}) })
		})
	requirePanicsContaining(t, "annotate: method Flush is promoted to annotate_test.specSvc from the embedded *annotate_test.specSvcBase",
		func() {
			annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) { a.Method((*specSvc).Flush, DbAnnotation{Table: "x"}) })
		})
	requireLen(t, annotated.Method(specSvcBase.Touch).GetAll[any](), 0)
}

func TestPublic_MethodPromotedBelongsToDeclaringType(t *testing.T) {
	// the function Method may name a promoted method: it annotates the declaring type
	annotate.Method(specSvc.Touch, DbAnnotation{Table: "touch"})
	annotate.Method((*specSvc).Flush, DbAnnotation{Table: "flush"})

	// stored on the type that declares the method
	touch := annotated.Method(specSvcBase.Touch)
	db, ok := touch.GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "touch", db.Table)
	requireEqual(t, reflect.TypeFor[specSvcBase](), touch.Recv())

	flush := annotated.Method((*specSvcBase).Flush)
	db, ok = flush.GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "flush", db.Table)
	requireEqual(t, reflect.TypeFor[*specSvcBase](), flush.Recv())

	// the promoted method is the same target
	db, _ = annotated.Method(specSvc.Touch).GetOne[DbAnnotation]()
	requireEqual(t, "touch", db.Table)

	// the message names the declaring type
	requirePanicsContaining(t, "cannot be added to method annotate_test.specSvcBase.Touch more than once", func() {
		annotate.Method(specSvcBase.Touch, DbAnnotation{Table: "again"})
	})
}

// ifaceHolder gets Read from an embedded interface: Read belongs to ifaceHolder.
type ifaceHolder struct{ io.Reader }

// otherIfaceHolder also embeds io.Reader.
type otherIfaceHolder struct{ io.Reader }

func TestPublic_StructMethodFromEmbeddedInterface(t *testing.T) {
	annotate.Struct(func(h *ifaceHolder, a *annotate.StructAnnotator) {
		a.Method(ifaceHolder.Read, DbAnnotation{Table: "holder_read"})
	})
	read := annotated.Method(ifaceHolder.Read)
	requireEqual(t, reflect.TypeFor[ifaceHolder](), read.Recv())
	requireLen(t, read.GetAll[any](), 1)

	// io.Reader.Read and the Read of another struct are not changed
	requireLen(t, annotated.Method(io.Reader.Read).GetAll[any](), 0)
	requireLen(t, annotated.Method(otherIfaceHolder.Read).GetAll[any](), 0)
}

func TestPublic_StructMethodAddHookRejects(t *testing.T) {
	// Find takes an argument, so NoArgsAnnotation rejects it.
	requirePanicsContaining(t, "must take no arguments", func() {
		annotate.Struct(func(s *specSvc, a *annotate.StructAnnotator) { a.Method(specSvc.Find, NoArgsAnnotation{}) })
	})
	requireLen(t, annotated.Method(specSvc.Find).GetAll[any](), 0)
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
func annotateColumn[F any](a *annotate.StructAnnotator, fieldPtr *F, column string, extra ...annotate.AnyFieldAnnotation) {
	a.Field(fieldPtr, append([]annotate.AnyFieldAnnotation{DbAnnotation{Table: column}}, extra...)...)
}

func TestPublic_ComposedAnnotationSets(t *testing.T) {
	type Composed struct {
		Email  string
		Backup string
	}
	annotate.Struct(func(c *Composed, a *annotate.StructAnnotator) {
		a.Field(&c.Email, emailRules()...)
		annotateColumn(a, &c.Backup, "backup_email", emailRules()...)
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
