package annotated_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
)

// Tests of the loops that readers write to find the annotated fields and methods of a type: over
// reflect.VisibleFields with ReflectField, and over the method set with ReflectMethod.

type loopInner struct{ B string }
type loopPtrInner struct{ P string }
type loopNested struct{ N string }
type loopOuter struct {
	A string
	loopInner
	*loopPtrInner
	Nested loopNested
	C      int
}

// fieldsWith returns "name[index]=annotation" for each field of structType and each of its
// annotations of type A.
func fieldsWith[A any](t *testing.T, structType reflect.Type, describe func(f reflect.StructField, a A) string) []string {
	t.Helper()
	var got []string
	for _, field := range reflect.VisibleFields(structType) {
		target, ok := annotated.ReflectField(structType, field)
		requireEqual(t, true, ok)
		for _, a := range target.GetAll[A]() {
			got = append(got, describe(field, a))
		}
	}
	return got
}

func TestPublic_FieldLoop(t *testing.T) {
	annotate.FieldsOf(func(o *loopOuter, f *annotate.Fields) {
		f.Add(&o.A, RoleAnnotation{Role: "a1"}, DbAnnotation{Table: "a"}, RoleAnnotation{Role: "a2"})
		f.Add(&o.C, DbAnnotation{Table: "c"})
	})
	// promoted and nested fields are annotated in the structs that declare them
	annotate.FieldsOf(func(i *loopInner, f *annotate.Fields) { f.Add(&i.B, RoleAnnotation{Role: "b"}) })
	annotate.FieldsOf(func(p *loopPtrInner, f *annotate.Fields) { f.Add(&p.P, RoleAnnotation{Role: "p"}) })
	annotate.FieldsOf(func(n *loopNested, f *annotate.Fields) { f.Add(&n.N, RoleAnnotation{Role: "nested"}) })
	outer := reflect.TypeFor[loopOuter]()
	value := reflect.ValueOf(loopOuter{A: "va", loopInner: loopInner{B: "vb"}, loopPtrInner: &loopPtrInner{P: "vp"}})

	t.Run("own and promoted fields, once for each annotation", func(t *testing.T) {
		got := fieldsWith(t, outer, func(f reflect.StructField, role RoleAnnotation) string {
			// the index is the path in loopOuter
			return fmt.Sprintf("%s%v=%s:%v", f.Name, f.Index, role.Role, value.FieldByIndex(f.Index))
		})
		// the field N of the nested struct is not a field of loopOuter
		requireEqual(t, "[A[0]=a1:va A[0]=a2:va B[1 0]=b:vb P[2 0]=p:vp]", fmt.Sprint(got))
	})

	t.Run("by interface", func(t *testing.T) {
		got := fieldsWith(t, outer, func(f reflect.StructField, a any) string { return f.Name })
		requireEqual(t, "[A A A B P C]", fmt.Sprint(got))
	})

	t.Run("the nested struct has its own fields", func(t *testing.T) {
		got := fieldsWith(t, reflect.TypeFor[loopNested](), func(f reflect.StructField, role RoleAnnotation) string {
			return f.Name + "=" + role.Role
		})
		requireEqual(t, "[N=nested]", fmt.Sprint(got))
	})

	t.Run("a pointer type gives the same targets", func(t *testing.T) {
		for _, field := range reflect.VisibleFields(outer) {
			byValue, _ := annotated.ReflectField(outer, field)
			byPtr, ok := annotated.ReflectField(reflect.PointerTo(outer), field)
			requireEqual(t, true, ok)
			requireEqual(t, len(byValue.GetAll[any]()), len(byPtr.GetAll[any]()))
		}
	})
}

func TestPublic_FieldTargetAccessors(t *testing.T) {
	// a promoted field: the target is the field of the struct that declares it
	sf, _ := reflect.TypeFor[loopOuter]().FieldByName("B")
	f, ok := annotated.ReflectField(reflect.TypeFor[loopOuter](), sf)
	requireEqual(t, true, ok)
	requireEqual(t, reflect.TypeFor[loopInner](), f.StructType())
	requireEqual(t, "B", f.Field().Name)
	requireEqual(t, "[0]", fmt.Sprint(f.Field().Index))

	requireEqual(t, true, annotated.FieldTarget{}.StructType() == nil)
	requireEqual(t, "", annotated.FieldTarget{}.Field().Name)
}

// loopCtrlBase is embedded in loopCtrl: its methods are promoted.
type loopCtrlBase struct{}

func (loopCtrlBase) Health() string  { return "ok" }
func (loopCtrlBase) Version() string { return "v1" }

type loopCtrl struct {
	loopCtrlBase
	prefix string
}

func (c loopCtrl) Get() string     { return c.prefix + "get" }    // value receiver
func (c *loopCtrl) Create() string { return c.prefix + "create" } // pointer receiver
func (loopCtrl) Helper() string    { return "" }                  // not annotated

type loopCtrlIface interface {
	Get() string
	List() []string
}

func TestPublic_MethodLoop(t *testing.T) {
	annotate.Method(loopCtrl.Get, HttpAnnotation{Path: "/get"}, RoleAnnotation{Role: "reader"})
	annotate.Method((*loopCtrl).Create, HttpAnnotation{Path: "/create"}, RoleAnnotation{Role: "writer"})
	annotate.Method(loopCtrlBase.Health, HttpAnnotation{Path: "/health"})
	annotate.Method(loopCtrlIface.List, HttpAnnotation{Path: "/list"})

	t.Run("value, pointer and promoted methods, called on *T", func(t *testing.T) {
		v := reflect.ValueOf(&loopCtrl{prefix: "p:"})
		var got []string
		// the method set of *T has the value-receiver, the pointer-receiver and the promoted
		// methods
		for i := range v.Type().NumMethod() {
			m := v.Type().Method(i)
			target, ok := annotated.ReflectMethod(v.Type(), m.Name)
			requireEqual(t, true, ok)
			for _, http := range target.GetAll[HttpAnnotation]() {
				res := v.Method(i).Call(nil)[0].String()
				got = append(got, m.Name+"="+http.Path+":"+res)
			}
		}
		// sorted by name, as reflect lists them
		requireEqual(t, "[Create=/create:p:create Get=/get:p:get Health=/health:ok]", fmt.Sprint(got))
	})

	t.Run("the method set of T has no pointer-receiver methods", func(t *testing.T) {
		typ := reflect.TypeFor[loopCtrl]()
		var got []string
		for i := range typ.NumMethod() {
			target, _ := annotated.ReflectMethod(typ, typ.Method(i).Name)
			if target.Has[HttpAnnotation]() {
				got = append(got, typ.Method(i).Name)
			}
		}
		requireEqual(t, "[Get Health]", fmt.Sprint(got))
	})

	t.Run("an interface type", func(t *testing.T) {
		typ := reflect.TypeFor[loopCtrlIface]()
		var got []string
		for i := range typ.NumMethod() {
			target, _ := annotated.ReflectMethod(typ, typ.Method(i).Name)
			for _, http := range target.GetAll[HttpAnnotation]() {
				got = append(got, typ.Method(i).Name+"="+http.Path)
			}
		}
		// loopCtrlIface.Get is not connected to loopCtrl.Get
		requireEqual(t, "[List=/list]", fmt.Sprint(got))
	})
}
