package annotated_test

import (
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
)

func TestPublic_MethodAddGetAll(t *testing.T) {
	annotate.Method(Service.Save,
		DbAnnotation{Table: "svc"},
		MethodOnlyAnnotation{},
	)

	all := annotated.Method(Service.Save).GetAll[any]()
	requireLen(t, all, 2)
	requireEqual(t, DbAnnotation{Table: "svc"}, all[0].(DbAnnotation))

	db := annotated.Method(Service.Save).GetAll[DbAnnotation]()
	requireLen(t, db, 1)
	requireEqual(t, "svc", db[0].Table)
}

func TestPublic_ReflectMethodReadsSameTarget(t *testing.T) {
	// Service.Save was annotated in TestPublic_MethodAddGetAll; ReflectMethod must address the
	// same target, whether given the value type or the pointer type (canonical identity).
	hVal, ok := annotated.ReflectMethod(reflect.TypeOf(Service{}), "Save")
	if !ok {
		t.Fatalf("ReflectMethod(value): method not found")
	}
	requireLen(t, hVal.GetAll[DbAnnotation](), 1)

	hPtr, ok := annotated.ReflectMethod(reflect.TypeOf(&Service{}), "Save")
	if !ok {
		t.Fatalf("ReflectMethod(pointer): method not found")
	}
	requireLen(t, hPtr.GetAll[DbAnnotation](), 1)
}

func TestPublic_ReflectMethodUnknownReportsFalse(t *testing.T) {
	if _, ok := annotated.ReflectMethod(reflect.TypeOf(Service{}), "Nope"); ok {
		t.Fatal("expected false for unknown method")
	}
}

func TestPublic_MethodPointerReceiver(t *testing.T) {
	annotate.Method((*Service).Reset, DbAnnotation{Table: "reset_col"})
	got := annotated.Method((*Service).Reset).GetAll[DbAnnotation]()
	requireLen(t, got, 1)
	requireEqual(t, "reset_col", got[0].Table)
}

func TestPublic_MethodNotMethodExprPanics(t *testing.T) {
	plain := func(Service) {}
	requirePanicsContaining(t, "annotated: func(annotated_test.Service) is not a method", func() {
		annotated.Method(plain)
	})
	var s Service
	requirePanicsContaining(t, "bound value", func() {
		annotated.Method(s.Save)
	})
	requirePanicsContaining(t, "annotated: expected a method expression", func() {
		annotated.Method(42)
	})
}

// ---------------------------------------------------------------------------
// Interface methods
// ---------------------------------------------------------------------------

func TestPublic_MethodInterfaceAddGetAll(t *testing.T) {
	annotate.Method(Repository.List, DbAnnotation{Table: "repo_list"})

	// read via the expression and via the reflect/reader form: same target.
	got := annotated.Method(Repository.List).GetAll[DbAnnotation]()
	requireLen(t, got, 1)
	requireEqual(t, "repo_list", got[0].Table)

	h, ok := annotated.ReflectMethod(reflect.TypeFor[Repository](), "List")
	if !ok {
		t.Fatalf("ReflectMethod: method not found")
	}
	requireLen(t, h.GetAll[DbAnnotation](), 1)
}

func TestPublic_MethodInterfaceVsConcreteAreSeparate(t *testing.T) {
	annotate.Method(Repository.Find, DbAnnotation{Table: "iface_find"})
	annotate.Method(ListService.List, DbAnnotation{Table: "concrete_list"})

	iface := annotated.Method(Repository.Find).GetAll[DbAnnotation]()
	requireLen(t, iface, 1)
	requireEqual(t, "iface_find", iface[0].Table)

	concrete := annotated.Method(ListService.List).GetAll[DbAnnotation]()
	requireLen(t, concrete, 1)
	requireEqual(t, "concrete_list", concrete[0].Table)
}

func TestPublic_MethodAnonymousInterface(t *testing.T) {
	type anon = interface{ Ping() string }
	annotate.Method(anon.Ping, DbAnnotation{Table: "anon_ping"})

	// An independently-written identical anonymous interface is the same reflect.Type, so it
	// addresses the same target.
	at := reflect.TypeOf((*interface{ Ping() string })(nil)).Elem()
	h, ok := annotated.ReflectMethod(at, "Ping")
	if !ok {
		t.Fatalf("ReflectMethod: method not found")
	}
	got := h.GetAll[DbAnnotation]()
	requireLen(t, got, 1)
	requireEqual(t, "anon_ping", got[0].Table)
}

func TestPublic_ReflectMethodReaderLoop(t *testing.T) {
	// Repository.Find and Repository.List are annotated above; iterate the interface and read.
	it := reflect.TypeFor[Repository]()
	seen := map[string]string{}
	for i := 0; i < it.NumMethod(); i++ {
		name := it.Method(i).Name
		h, ok := annotated.ReflectMethod(it, name)
		if !ok {
			t.Fatalf("ReflectMethod: method not found")
		}
		if db := h.GetAll[DbAnnotation](); len(db) == 1 {
			seen[name] = db[0].Table
		}
	}
	requireEqual(t, "iface_find", seen["Find"])
	requireEqual(t, "repo_list", seen["List"])
}

func TestPublic_GetOnUnannotatedMethodIsEmpty(t *testing.T) {
	// Service.Save is annotated, but its annotations are DbAnnotation/MethodOnly, not Http.
	requireLen(t, annotated.Method(Service.Save).GetAll[HttpAnnotation](), 0)
}
