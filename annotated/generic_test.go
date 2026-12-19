package annotated_test

import (
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
)

// Generic types: all instantiations of a generic type are one target, like they have the same
// struct tags.

type genBox[T any] struct {
	V    T `json:"v"`
	Name string
}

func (b *genBox[T]) Get() T    { return b.V }
func (genBox[T]) Kind() string { return "box" }

// genBoxHolder gets V, Name, Get and Kind from the embedded genBox[int].
type genBoxHolder struct{ genBox[int] }

// genBoxHolderOf is generic and gets them from the embedded genBox[T].
type genBoxHolderOf[T any] struct{ genBox[T] }

// genShadow declares its own Get, which shadows the Get of the embedded genBox[T].
type genShadow[T any] struct{ genBox[T] }

func (genShadow[T]) Get() T { var zero T; return zero }

// genGetter is a generic interface.
type genGetter[T any] interface{ Get() T }

func init() {
	annotate.Type[genBox[any]](DbAnnotation{Table: "boxes"})
	annotate.FieldsOf(func(b *genBox[any], f *annotate.Fields) {
		f.Add(&b.V, DbAnnotation{Table: "v"})
	})
	annotate.Method((*genBox[any]).Get, HttpAnnotation{Path: "/get"})
	annotate.Method(genBox[any].Kind, HttpAnnotation{Path: "/kind"})
	annotate.Method(genGetter[any].Get, HttpAnnotation{Path: "/iface"})
}

func TestPublic_GenericInstantiationsShareAnnotations(t *testing.T) {
	for name, typ := range map[string]reflect.Type{
		"the annotated instantiation":    reflect.TypeFor[genBox[any]](),
		"another instantiation":          reflect.TypeFor[genBox[int]](),
		"a pointer to an instantiation":  reflect.TypeFor[*genBox[[]byte]](),
		"a generic type as the argument": reflect.TypeFor[genBox[genBox[int]]](),
	} {
		tt := annotated.ReflectType(typ)
		db, ok := tt.GetOne[DbAnnotation]()
		if !ok || db.Table != "boxes" {
			t.Fatalf("%s: type: got %v, %v", name, db, ok)
		}
		// the target keeps the instantiation it was got for
		structType := typ
		if structType.Kind() == reflect.Pointer {
			structType = structType.Elem()
		}
		requireEqual(t, structType, tt.Type())

		v, ok := annotated.ReflectField(typ, structType.Field(0))
		if !ok {
			t.Fatalf("%s: field V not found", name)
		}
		if db, ok := v.GetOne[DbAnnotation](); !ok || db.Table != "v" {
			t.Fatalf("%s: field V: got %v, %v", name, db, ok)
		}
		requireEqual(t, structType, v.StructType())
		nameField, _ := annotated.ReflectField(typ, structType.Field(1))
		requireLen(t, nameField.GetAll[any](), 0)

		ptrType := reflect.PointerTo(structType)
		get := mustReflectMethod(t, ptrType, "Get")
		if h, ok := get.GetOne[HttpAnnotation](); !ok || h.Path != "/get" {
			t.Fatalf("%s: method Get: got %v, %v", name, h, ok)
		}
		requireEqual(t, ptrType, get.Recv())
		kind := mustReflectMethod(t, ptrType, "Kind")
		if h, ok := kind.GetOne[HttpAnnotation](); !ok || h.Path != "/kind" {
			t.Fatalf("%s: method Kind: got %v, %v", name, h, ok)
		}
		requireEqual(t, structType, kind.Recv())
	}

	// method expressions of other instantiations
	if h, ok := annotated.Method((*genBox[int]).Get).GetOne[HttpAnnotation](); !ok || h.Path != "/get" {
		t.Fatalf("Method((*genBox[int]).Get): got %v, %v", h, ok)
	}
	if h, ok := annotated.Method(genBox[bool].Kind).GetOne[HttpAnnotation](); !ok || h.Path != "/kind" {
		t.Fatalf("Method(genBox[bool].Kind): got %v, %v", h, ok)
	}

	// a generic interface; its method is not connected to genBox.Get
	if h, ok := annotated.Method(genGetter[string].Get).GetOne[HttpAnnotation](); !ok || h.Path != "/iface" {
		t.Fatalf("Method(genGetter[string].Get): got %v, %v", h, ok)
	}
}

func TestPublic_GenericEmbeddedInstantiation(t *testing.T) {
	for name, typ := range map[string]reflect.Type{
		"embedded genBox[int]":   reflect.TypeFor[genBoxHolder](),
		"embedded genBox[T]":     reflect.TypeFor[genBoxHolderOf[string]](),
		"embedded genBox[T] (2)": reflect.TypeFor[genBoxHolderOf[error]](),
	} {
		var fields []string
		for _, field := range reflect.VisibleFields(typ) {
			f, _ := annotated.ReflectField(typ, field)
			for _, db := range f.GetAll[DbAnnotation]() {
				fields = append(fields, field.Name+"="+db.Table)
			}
		}
		if len(fields) != 1 || fields[0] != "V=v" {
			t.Fatalf("%s: fields: got %v", name, fields)
		}

		for method, path := range map[string]string{"Get": "/get", "Kind": "/kind"} {
			h, ok := mustReflectMethod(t, reflect.PointerTo(typ), method).GetOne[HttpAnnotation]()
			if !ok || h.Path != path {
				t.Fatalf("%s: method %s: got %v, %v", name, method, h, ok)
			}
		}
		// the holder itself is not annotated
		requireLen(t, annotated.ReflectType(typ).GetAll[any](), 0)
	}
}

func TestPublic_GenericShadowingMethodIsSeparateTarget(t *testing.T) {
	requireLen(t, mustReflectMethod(t, reflect.TypeFor[genShadow[int]](), "Get").GetAll[any](), 0)
	requireLen(t, annotated.Method(genShadow[string].Get).GetAll[any](), 0)
	// Kind is still promoted from genBox
	requireLen(t, annotated.Method(genShadow[string].Kind).GetAll[HttpAnnotation](), 1)
}

func TestPublic_GenericAddThroughOtherInstantiation(t *testing.T) {
	const generic = "(the same target for all instantiations of annotated_test.genBox)"

	// a not Repeatable annotation type is on the target already
	requirePanicsContaining(t, "cannot be added to type annotated_test.genBox[int] "+generic+" more than once",
		func() { annotate.Type[genBox[int]](DbAnnotation{Table: "again"}) })
	requirePanicsContaining(t, "cannot be added to field annotated_test.genBox[int].V "+generic+" more than once",
		func() {
			annotate.FieldsOf(func(b *genBox[int], f *annotate.Fields) { f.Add(&b.V, DbAnnotation{Table: "again"}) })
		})
	requirePanicsContaining(t, "cannot be added to method *annotated_test.genBox[int].Get "+generic+" more than once",
		func() { annotate.Method((*genBox[int]).Get, HttpAnnotation{Path: "again"}) })

	// other annotations are added to the same target
	annotate.FieldsOf(func(b *genBox[string], f *annotate.Fields) {
		f.Add(&b.Name, RoleAnnotation{Role: "string"})
	})
	annotate.FieldsOf(func(b *genBox[float64], f *annotate.Fields) {
		f.Add(&b.Name, RoleAnnotation{Role: "float64"})
	})
	roles := fieldTargetByName[genBox[bool]](t, "Name").GetAll[RoleAnnotation]()
	if len(roles) != 2 || roles[0].Role != "string" || roles[1].Role != "float64" {
		t.Fatalf("roles: got %v", roles)
	}
}

// Types declared in functions. A type declared in a generic function has the type arguments of
// the function in its name, like an instantiation of a generic type.

type genLocal[T any] struct{ A T }

// genLocalA, genLocalB and genLocalGeneric declare their own local type with the name genLocal,
// which shadows the package-level genLocal. If table is not empty, they annotate its field.

func genLocalA[T any]() reflect.Type {
	type genLocal struct{ A T }
	return reflect.TypeFor[genLocal]()
}

func genLocalB[T any](table string) reflect.Type {
	type genLocal struct{ B T }
	if table != "" {
		annotate.FieldsOf(func(l *genLocal, f *annotate.Fields) { f.Add(&l.B, DbAnnotation{Table: table}) })
	}
	return reflect.TypeFor[genLocal]()
}

func genLocalGeneric[T any](table string) reflect.Type {
	type genLocal[U any] struct{ C U }
	if table != "" {
		annotate.FieldsOf(func(l *genLocal[T], f *annotate.Fields) { f.Add(&l.C, DbAnnotation{Table: table}) })
	}
	return reflect.TypeFor[genLocal[T]]()
}

func TestPublic_GenericLocalTypes(t *testing.T) {
	// a type declared in a generic function is named with the type arguments of the function
	requireEqual(t, "genLocal[int]", genLocalA[int]().Name())

	// the local type of a generic function is one target for all instantiations of the function
	genLocalB[int]("local B")
	requireFirstFieldTable(t, genLocalB[string](""), "local B")

	// a local generic type is one target for all its instantiations
	genLocalGeneric[int]("local generic")
	requireFirstFieldTable(t, genLocalGeneric[string](""), "local generic")

	// The types named genLocal are different declarations. The ones with another layout do not
	// share annotations.
	annotate.Type[genLocal[int]](DbAnnotation{Table: "package-level"})
	requireLen(t, annotated.ReflectType(genLocalB[int]("")).GetAll[any](), 0)
	requireLen(t, annotated.ReflectType(genLocalGeneric[int]("")).GetAll[any](), 0)
	pkgLevel := reflect.TypeFor[genLocal[string]]()
	f, _ := annotated.ReflectField(pkgLevel, pkgLevel.Field(0))
	requireLen(t, f.GetAll[any](), 0)

	// A known limitation (see the package doc of annotate): genLocalA declares a type with the
	// same name and the same layout as the package-level genLocal, so it shares its annotations.
	requireLen(t, annotated.ReflectType(genLocalA[int]()).GetAll[DbAnnotation](), 1)
}

// requireFirstFieldTable checks the DbAnnotation of the first field of the struct type typ.
func requireFirstFieldTable(t *testing.T, typ reflect.Type, table string) {
	t.Helper()
	f, ok := annotated.ReflectField(typ, typ.Field(0))
	db, found := f.GetOne[DbAnnotation]()
	if !ok || !found || db.Table != table {
		t.Fatalf("%s.%s: got %v, %v, %v", typ, typ.Field(0).Name, db, ok, found)
	}
}
