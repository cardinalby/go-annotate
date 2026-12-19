package annotate_test

import (
	"io"
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
)

// Tests of the functions Type and Method (FieldsOf is tested in fields_test.go). They use the
// global registry, so each test annotates its own types.

// ---------------------------------------------------------------------------
// Type
// ---------------------------------------------------------------------------

func TestPublic_TypeSecondAddAppends(t *testing.T) {
	type DoubleAdd struct{ X int }
	annotate.Type[DoubleAdd](DbAnnotation{Table: "a"})
	// another package may add its own annotations to the same type
	target := annotate.Type[DoubleAdd](HttpAnnotation{Path: "/b"})
	requireLen(t, target.GetAll[any](), 2)
	requirePanicsContaining(t, "annotation annotate_test.DbAnnotation cannot be added to type annotate_test.DoubleAdd more than once", func() {
		annotate.Type[DoubleAdd](DbAnnotation{Table: "c"})
	})
}

func TestPublic_PointerAnnotationPanics(t *testing.T) {
	type PtrAnnType struct{ X int }
	requirePanicsContaining(t, "is a pointer", func() {
		annotate.Type[PtrAnnType](&DbAnnotation{Table: "x"})
	})
	// nothing was stored, so a correct add still works
	annotate.Type[PtrAnnType](DbAnnotation{Table: "x"})
	requireLen(t, annotated.Type[PtrAnnType]().GetAll[any](), 1)

	type PtrAnnField struct{ Name string }
	requirePanicsContaining(t, "is a pointer", func() {
		annotate.FieldsOf(func(s *PtrAnnField, f *annotate.Fields) { f.Add(&s.Name, &DbAnnotation{Table: "x"}) })
	})
}

func TestPublic_TypeAddHookGetsElemType(t *testing.T) {
	// UserOnlyAnnotation accepts only reflect.TypeFor[User](); via *User it must still see User.
	// (User is not annotated through the global registry anywhere else.)
	requireNotPanics(t, func() {
		annotate.Type[*User](UserOnlyAnnotation{})
	})
	requireLen(t, annotated.Type[User]().GetAll[UserOnlyAnnotation](), 1)
}

func TestPublic_AddReturnsTarget(t *testing.T) {
	type AddResult struct{ Name string }

	typ := annotate.Type[AddResult](DbAnnotation{Table: "t"})
	requireEqual(t, annotated.Type[AddResult](), typ)
	requireEqual(t, reflect.TypeFor[AddResult](), typ.Type())

	fields := annotate.FieldsOf(func(s *AddResult, f *annotate.Fields) {
		f.Add(&s.Name, DbAnnotation{Table: "col"})
	})
	requireEqual(t, typ, fields)
	field := fieldTargetByName[AddResult](t, "Name")

	method := annotate.Method(addResultSvc.Run, DbAnnotation{Table: "run"})
	requireEqual(t, reflect.TypeFor[addResultSvc](), method.Recv())
	requireEqual(t, "Run", method.Method().Name)

	// the returned targets read the annotations
	requireEqual(t, true, typ.Has[DbAnnotation]())
	requireEqual(t, true, field.Has[DbAnnotation]())
	requireEqual(t, true, method.Has[DbAnnotation]())
}

type addResultSvc struct{}

func (addResultSvc) Run() {}

// ---------------------------------------------------------------------------
// Method
// ---------------------------------------------------------------------------

func TestPublic_MethodSecondAddAppends(t *testing.T) {
	annotate.Method(Service.Ping, DbAnnotation{Table: "a"})
	target := annotate.Method(Service.Ping, HttpAnnotation{Path: "/b"})
	requireLen(t, target.GetAll[any](), 2)
	requirePanicsContaining(t, "cannot be added to method annotate_test.Service.Ping more than once", func() {
		annotate.Method(Service.Ping, DbAnnotation{Table: "c"})
	})
}

func TestPublic_MethodUnexportedPanics(t *testing.T) {
	requirePanicsContaining(t, "annotate: annotate_test.Service.hidden is not exported", func() {
		annotate.Method(Service.hidden, DbAnnotation{Table: "x"})
	})
}

func TestPublic_MethodAddHookAccepts(t *testing.T) {
	// Load takes no arguments, so NoArgsAnnotation accepts it.
	requireNotPanics(t, func() {
		annotate.Method(Service.Load, NoArgsAnnotation{})
	})
	requireLen(t, annotated.Method(Service.Load).GetAll[NoArgsAnnotation](), 1)
}

func TestPublic_MethodAddHookRejects(t *testing.T) {
	// Delete takes an int argument, so NoArgsAnnotation rejects it.
	requirePanicsContaining(t, "must take no arguments", func() {
		annotate.Method((*Service).Delete, NoArgsAnnotation{})
	})
}

func TestPublic_MethodRejectsPlainFunc(t *testing.T) {
	plain := func(Service) {}
	requirePanicsContaining(t, "annotate: func(annotate_test.Service) is not a method", func() {
		annotate.Method(plain, DbAnnotation{Table: "x"})
	})
}

func TestPublic_MethodRejectsBoundValue(t *testing.T) {
	// A bound method value (s.Save) has no receiver parameter, so it cannot be a method expression.
	var s Service
	requirePanicsContaining(t, "bound value", func() {
		annotate.Method(s.Save, DbAnnotation{Table: "x"})
	})
}

func TestPublic_MethodRejectsNonFunc(t *testing.T) {
	requirePanicsContaining(t, "annotate: expected a method expression", func() {
		annotate.Method(42, DbAnnotation{Table: "x"})
	})
}

// methodSvcBase is embedded in methodSvc: its methods are promoted to methodSvc.
type methodSvcBase struct{ pad int }

func (methodSvcBase) Touch() string  { return "" } // value receiver
func (*methodSvcBase) Flush() string { return "" } // pointer receiver

type methodSvc struct {
	Name string
	methodSvcBase
}

func (methodSvc) Save() string      { return "" } // value receiver
func (methodSvc) Load() string      { return "" } // value receiver
func (*methodSvc) Delete() string   { return "" } // pointer receiver
func (methodSvc) Untouched() string { return "" } // never annotated

func TestPublic_MethodReceivers(t *testing.T) {
	// value receiver
	annotate.Method(methodSvc.Save, DbAnnotation{Table: "save"}, MethodOnlyAnnotation{})
	// pointer receiver
	annotate.Method((*methodSvc).Delete, DbAnnotation{Table: "delete"})
	// value-receiver method written with the pointer type
	annotate.Method((*methodSvc).Load, DbAnnotation{Table: "load"})

	save := annotated.Method(methodSvc.Save)
	requireLen(t, save.GetAll[any](), 2)
	db, ok := save.GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "save", db.Table)
	requireEqual(t, reflect.TypeFor[methodSvc](), save.Recv())

	del := annotated.Method((*methodSvc).Delete)
	db, ok = del.GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "delete", db.Table)
	requireEqual(t, reflect.TypeFor[*methodSvc](), del.Recv())

	// the same target as annotated.Method(methodSvc.Load) and ReflectMethod
	db, ok = annotated.Method(methodSvc.Load).GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "load", db.Table)
	db, _ = mustReflectMethod(t, reflect.TypeFor[methodSvc](), "Load").GetOne[DbAnnotation]()
	requireEqual(t, "load", db.Table)

	// other methods and the type are separate targets
	requireLen(t, annotated.Method(methodSvc.Untouched).GetAll[any](), 0)
	requireLen(t, annotated.Type[methodSvc]().GetAll[any](), 0)
}

func TestPublic_MethodPromotedBelongsToDeclaringType(t *testing.T) {
	// a promoted method annotates the type that declares it
	annotate.Method(methodSvc.Touch, DbAnnotation{Table: "touch"})
	annotate.Method((*methodSvc).Flush, DbAnnotation{Table: "flush"})

	// stored on the type that declares the method
	touch := annotated.Method(methodSvcBase.Touch)
	db, ok := touch.GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "touch", db.Table)
	requireEqual(t, reflect.TypeFor[methodSvcBase](), touch.Recv())

	flush := annotated.Method((*methodSvcBase).Flush)
	db, ok = flush.GetOne[DbAnnotation]()
	requireEqual(t, true, ok)
	requireEqual(t, "flush", db.Table)
	requireEqual(t, reflect.TypeFor[*methodSvcBase](), flush.Recv())

	// the promoted method is the same target
	db, _ = annotated.Method(methodSvc.Touch).GetOne[DbAnnotation]()
	requireEqual(t, "touch", db.Table)

	// the message names the declaring type
	requirePanicsContaining(t, "cannot be added to method annotate_test.methodSvcBase.Touch more than once", func() {
		annotate.Method(methodSvcBase.Touch, DbAnnotation{Table: "again"})
	})
}

// ifaceHolder gets Read from an embedded interface: Read belongs to ifaceHolder.
type ifaceHolder struct{ io.Reader }

// otherIfaceHolder also embeds io.Reader.
type otherIfaceHolder struct{ io.Reader }

func TestPublic_MethodFromEmbeddedInterface(t *testing.T) {
	annotate.Method(ifaceHolder.Read, DbAnnotation{Table: "holder_read"})
	read := annotated.Method(ifaceHolder.Read)
	requireEqual(t, reflect.TypeFor[ifaceHolder](), read.Recv())
	requireLen(t, read.GetAll[any](), 1)

	// io.Reader.Read and the Read of another struct are not changed
	requireLen(t, annotated.Method(io.Reader.Read).GetAll[any](), 0)
	requireLen(t, annotated.Method(otherIfaceHolder.Read).GetAll[any](), 0)
}
