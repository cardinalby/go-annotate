package annotated_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
)

// EnumAnnotation is used only by the enumeration tests, so that the tests of the public
// functions see only their own targets in the shared global registry.
type EnumAnnotation struct {
	annotate.Annotation
	annotate.Repeatable
	ID string
}

func (a EnumAnnotation) EnumID() string { return a.ID }

type enumIdentified interface{ EnumID() string }

type enumA struct{ F1, F2 string }
type enumB struct{ F1 string }
type enumSvc struct{}

func (enumSvc) Run()   {}
func (*enumSvc) Stop() {}

type enumIface interface{ Do() }

func TestPublic_Enumeration(t *testing.T) {
	annotate.Type[enumB](EnumAnnotation{ID: "type B"})
	annotate.Field(fieldRef[enumA](t, "F2"), EnumAnnotation{ID: "A.F2"}, DbAnnotation{Table: "f2"})
	annotate.Type[enumA](DbAnnotation{Table: "a"}, EnumAnnotation{ID: "type A 1"}, EnumAnnotation{ID: "type A 2"})
	annotate.Method((*enumSvc).Stop, EnumAnnotation{ID: "Stop"})
	annotate.Field(fieldRef[enumA](t, "F1"), EnumAnnotation{ID: "A.F1"})
	annotate.Method(enumIface.Do, EnumAnnotation{ID: "Do"})
	annotate.Method(enumSvc.Run, EnumAnnotation{ID: "Run"})
	annotate.Field(fieldRef[enumB](t, "F1"), DbAnnotation{Table: "no enum annotation"})

	t.Run("types, in the order they were added", func(t *testing.T) {
		var got []string
		for typ, a := range annotated.IterateTypesWith[EnumAnnotation]() {
			got = append(got, typ.Type().Name()+"="+a.ID)
		}
		requireEqual(t, "[enumB=type B enumA=type A 1 enumA=type A 2]", fmt.Sprint(got))
	})

	t.Run("fields", func(t *testing.T) {
		var got []string
		for f, a := range annotated.IterateFieldsWith[EnumAnnotation]() {
			ref := f.Ref()
			got = append(got, ref.StructType().Name()+"."+ref.Field().Name+"="+a.ID)
			// the yielded target reads the same field
			requireEqual(t, true, f.Has[EnumAnnotation]())
		}
		requireEqual(t, "[enumA.F2=A.F2 enumA.F1=A.F1]", fmt.Sprint(got))
	})

	t.Run("methods", func(t *testing.T) {
		var got []string
		for h, a := range annotated.IterateMethodsWith[EnumAnnotation]() {
			got = append(got, h.Recv().String()+"."+h.Method().Name+"="+a.ID)
			// the yielded target reads the same method
			same, ok := h.GetOne[EnumAnnotation]()
			requireEqual(t, true, ok)
			requireEqual(t, a.ID, same.ID)
		}
		requireEqual(t,
			"[*annotated_test.enumSvc.Stop=Stop annotated_test.enumIface.Do=Do annotated_test.enumSvc.Run=Run]",
			fmt.Sprint(got))
	})

	t.Run("by interface", func(t *testing.T) {
		var got []string
		for _, a := range annotated.IterateTypesWith[enumIdentified]() {
			got = append(got, a.EnumID())
		}
		requireEqual(t, "[type B type A 1 type A 2]", fmt.Sprint(got))
	})

	t.Run("stops when the loop breaks", func(t *testing.T) {
		n := 0
		for range annotated.IterateTypesWith[EnumAnnotation]() {
			n++
			break
		}
		requireEqual(t, 1, n)
		n = 0
		for range annotated.IterateFieldsWith[EnumAnnotation]() {
			n++
			break
		}
		requireEqual(t, 1, n)
		n = 0
		for range annotated.IterateMethodsWith[EnumAnnotation]() {
			n++
			break
		}
		requireEqual(t, 1, n)
	})

	t.Run("no match", func(t *testing.T) {
		type neverUsed struct{ annotate.Annotation }
		for range annotated.IterateTypesWith[neverUsed]() {
			t.Fatal("unexpected type")
		}
		for range annotated.IterateFieldsWith[neverUsed]() {
			t.Fatal("unexpected field")
		}
		for range annotated.IterateMethodsWith[neverUsed]() {
			t.Fatal("unexpected method")
		}
	})
}

type itInner struct{ B string }
type itPtrInner struct{ P string }
type itNested struct{ N string }
type itOuter struct {
	A string
	itInner
	*itPtrInner
	Nested itNested
	C      int
}

func TestPublic_TypeIterateFieldsWith(t *testing.T) {
	annotate.Struct(func(o *itOuter, a *annotate.StructAnnotator) {
		a.Field(&o.A, RoleAnnotation{Role: "a1"}, DbAnnotation{Table: "a"}, RoleAnnotation{Role: "a2"})
		a.Field(&o.C, DbAnnotation{Table: "c"})
	})
	// promoted and nested fields are annotated in the structs that declare them
	annotate.Struct(func(i *itInner, a *annotate.StructAnnotator) {
		a.Field(&i.B, RoleAnnotation{Role: "b"})
	})
	annotate.Struct(func(p *itPtrInner, a *annotate.StructAnnotator) {
		a.Field(&p.P, RoleAnnotation{Role: "p"})
	})
	annotate.Struct(func(n *itNested, a *annotate.StructAnnotator) {
		a.Field(&n.N, RoleAnnotation{Role: "nested"})
	})
	value := reflect.ValueOf(itOuter{A: "va", itInner: itInner{B: "vb"}, itPtrInner: &itPtrInner{P: "vp"}})

	t.Run("own and promoted fields, once for each annotation", func(t *testing.T) {
		var got []string
		for field, role := range annotated.Type[itOuter]().IterateFieldsWith[RoleAnnotation]() {
			// the index is the path in itOuter
			fieldValue := value.FieldByIndex(field.Index)
			got = append(got, fmt.Sprintf("%s%v=%s:%v", field.Name, field.Index, role.Role, fieldValue))
		}
		requireEqual(t, "[A[0]=a1:va A[0]=a2:va B[1 0]=b:vb P[2 0]=p:vp]", fmt.Sprint(got))
	})

	t.Run("a pointer type is the same target", func(t *testing.T) {
		var got []string
		for field, db := range annotated.ReflectType(reflect.TypeFor[*itOuter]()).IterateFieldsWith[DbAnnotation]() {
			got = append(got, field.Name+"="+db.Table)
		}
		requireEqual(t, "[A=a C=c]", fmt.Sprint(got))
	})

	t.Run("by interface", func(t *testing.T) {
		n := 0
		for range annotated.Type[itOuter]().IterateFieldsWith[any]() {
			n++
		}
		requireEqual(t, 6, n)
	})

	t.Run("a field of a nested struct is not a field of the outer struct", func(t *testing.T) {
		for field := range annotated.Type[itOuter]().IterateFieldsWith[RoleAnnotation]() {
			if field.Name == "N" {
				t.Fatal("a field of a nested struct was yielded")
			}
		}
		var got []string
		for field, role := range annotated.Type[itNested]().IterateFieldsWith[RoleAnnotation]() {
			got = append(got, field.Name+"="+role.Role)
		}
		requireEqual(t, "[N=nested]", fmt.Sprint(got))
	})

	t.Run("stops when the loop breaks", func(t *testing.T) {
		n := 0
		for range annotated.Type[itOuter]().IterateFieldsWith[RoleAnnotation]() {
			n++
			break
		}
		requireEqual(t, 1, n)
	})

	t.Run("not a struct", func(t *testing.T) {
		for range annotated.Type[int]().IterateFieldsWith[any]() {
			t.Fatal("unexpected field")
		}
		for range (annotated.TypeTarget{}).IterateFieldsWith[any]() {
			t.Fatal("unexpected field")
		}
	})
}

func TestPublic_FieldTargetAccessors(t *testing.T) {
	// a promoted field: the target is the field of the struct that declares it
	sf, _ := reflect.TypeFor[itOuter]().FieldByName("B")
	f, ok := annotated.ReflectField(reflect.TypeFor[itOuter](), sf)
	requireEqual(t, true, ok)
	requireEqual(t, reflect.TypeFor[itInner](), f.StructType())
	requireEqual(t, "B", f.Field().Name)
	requireEqual(t, "[0]", fmt.Sprint(f.Field().Index))

	requireEqual(t, true, annotated.FieldTarget{}.StructType() == nil)
	requireEqual(t, "", annotated.FieldTarget{}.Field().Name)
}

// itCtrlBase is embedded in itCtrl: its methods are promoted.
type itCtrlBase struct{}

func (itCtrlBase) Health() string  { return "ok" }
func (itCtrlBase) Version() string { return "v1" }

type itCtrl struct {
	itCtrlBase
	prefix string
}

func (c itCtrl) Get() string     { return c.prefix + "get" }    // value receiver
func (c *itCtrl) Create() string { return c.prefix + "create" } // pointer receiver
func (itCtrl) Helper() string    { return "" }                  // not annotated

type itCtrlIface interface {
	Get() string
	List() []string
}

func TestPublic_TypeIterateMethodsWith(t *testing.T) {
	annotate.Struct(func(c *itCtrl, a *annotate.StructAnnotator) {
		a.Method(itCtrl.Get, HttpAnnotation{Path: "/get"}, RoleAnnotation{Role: "reader"})
		a.Method((*itCtrl).Create, HttpAnnotation{Path: "/create"}, RoleAnnotation{Role: "writer"})
	})
	annotate.Struct(func(b *itCtrlBase, a *annotate.StructAnnotator) {
		a.Method(itCtrlBase.Health, HttpAnnotation{Path: "/health"})
	})
	annotate.Method(itCtrlIface.List, HttpAnnotation{Path: "/list"})

	ctrl := &itCtrl{prefix: "p:"}
	v := reflect.ValueOf(ctrl)

	t.Run("value, pointer and promoted methods, callable on *T", func(t *testing.T) {
		var got []string
		for m, http := range annotated.ReflectType(v.Type()).IterateMethodsWith[HttpAnnotation]() {
			// the method is described for *itCtrl: its Index works on a *itCtrl value
			requireEqual(t, reflect.TypeFor[*itCtrl](), m.Type.In(0))
			res := v.Method(m.Index).Call(nil)[0].String()
			got = append(got, m.Name+"="+http.Path+":"+res)
		}
		// sorted by name, as reflect lists them
		requireEqual(t, "[Create=/create:p:create Get=/get:p:get Health=/health:ok]", fmt.Sprint(got))
	})

	t.Run("the value type gives the same methods", func(t *testing.T) {
		n := 0
		for range annotated.Type[itCtrl]().IterateMethodsWith[HttpAnnotation]() {
			n++
		}
		requireEqual(t, 3, n)
	})

	t.Run("by interface, once for each annotation", func(t *testing.T) {
		var got []string
		for m, a := range annotated.Type[itCtrl]().IterateMethodsWith[any]() {
			got = append(got, fmt.Sprintf("%s:%T", m.Name, a))
		}
		requireEqual(t,
			"[Create:annotated_test.HttpAnnotation Create:annotated_test.RoleAnnotation "+
				"Get:annotated_test.HttpAnnotation Get:annotated_test.RoleAnnotation Health:annotated_test.HttpAnnotation]",
			fmt.Sprint(got))
	})

	t.Run("an interface type", func(t *testing.T) {
		var got []string
		for m, http := range annotated.Type[itCtrlIface]().IterateMethodsWith[HttpAnnotation]() {
			got = append(got, m.Name+"="+http.Path)
		}
		// itCtrlIface.Get is not connected to itCtrl.Get
		requireEqual(t, "[List=/list]", fmt.Sprint(got))
	})

	t.Run("stops when the loop breaks", func(t *testing.T) {
		n := 0
		for range annotated.Type[itCtrl]().IterateMethodsWith[any]() {
			n++
			break
		}
		requireEqual(t, 1, n)
	})

	t.Run("no methods", func(t *testing.T) {
		for range annotated.Type[int]().IterateMethodsWith[any]() {
			t.Fatal("unexpected method")
		}
		for range (annotated.TypeTarget{}).IterateMethodsWith[any]() {
			t.Fatal("unexpected method")
		}
	})
}
