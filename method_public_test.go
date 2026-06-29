package annotate

import (
	"reflect"
	"testing"
)

func TestPublic_MethodAddGetAll(t *testing.T) {
	Method(Service.Save).Add(
		DbAnnotation{Table: "svc"},
		MethodOnlyAnnotation{},
	)

	all := GetAll(Method(Service.Save))
	requireLen(t, all, 2)
	requireEqual(t, DbAnnotation{Table: "svc"}, all[0].(DbAnnotation))

	db := Get[DbAnnotation](Method(Service.Save))
	requireLen(t, db, 1)
	requireEqual(t, "svc", db[0].Table)
}

func TestPublic_ReflectMethodReadsSameTarget(t *testing.T) {
	// Service.Save was annotated in TestPublic_MethodAddGetAll; ReflectMethod must address the
	// same target, whether given the value type or the pointer type (canonical identity).
	hVal, err := ReflectMethod(reflect.TypeOf(Service{}), "Save")
	if err != nil {
		t.Fatalf("ReflectMethod(value): %v", err)
	}
	requireLen(t, Get[DbAnnotation](hVal), 1)

	hPtr, err := ReflectMethod(reflect.TypeOf(&Service{}), "Save")
	if err != nil {
		t.Fatalf("ReflectMethod(pointer): %v", err)
	}
	requireLen(t, Get[DbAnnotation](hPtr), 1)
}

func TestPublic_ReflectMethodUnknownErrors(t *testing.T) {
	if _, err := ReflectMethod(reflect.TypeOf(Service{}), "Nope"); err == nil {
		t.Fatal("expected error for unknown method")
	}
}

func TestPublic_MethodPointerReceiver(t *testing.T) {
	Method((*Service).Reset).Add(DbAnnotation{Table: "reset_col"})
	got := Get[DbAnnotation](Method((*Service).Reset))
	requireLen(t, got, 1)
	requireEqual(t, "reset_col", got[0].Table)
}

func TestPublic_MethodSecondAddPanics(t *testing.T) {
	Method(Service.Ping).Add(DbAnnotation{Table: "a"})
	requirePanicsContaining(t, "already added to method", func() {
		Method(Service.Ping).Add(HttpAnnotation{Path: "/b"})
	})
}

func TestPublic_MethodOnlyAnnotationRejectedElsewhere(t *testing.T) {
	type MethodOnlyTarget struct{ X int }
	requirePanicsContaining(t, "cannot be applied to types", func() {
		Type[MethodOnlyTarget]().Add(MethodOnlyAnnotation{})
	})
}

func TestPublic_MethodValidateMethodAccepts(t *testing.T) {
	// Load takes no arguments, so NoArgsAnnotation accepts it.
	requireNotPanics(t, func() {
		Method(Service.Load).Add(NoArgsAnnotation{})
	})
	requireLen(t, Get[NoArgsAnnotation](Method(Service.Load)), 1)
}

func TestPublic_MethodValidateMethodRejects(t *testing.T) {
	// Delete takes an int argument, so NoArgsAnnotation rejects it.
	requirePanicsContaining(t, "must take no arguments", func() {
		Method((*Service).Delete).Add(NoArgsAnnotation{})
	})
}

func TestPublic_MethodRejectsPlainFunc(t *testing.T) {
	plain := func(Service) {}
	requirePanicsContaining(t, "is not a method", func() {
		Method(plain).Add(DbAnnotation{Table: "x"})
	})
}

func TestPublic_MethodRejectsBoundValue(t *testing.T) {
	// A bound method value (s.Save) has no receiver parameter, so it cannot be a method expression.
	var s Service
	requirePanicsContaining(t, "bound value", func() {
		Method(s.Save).Add(DbAnnotation{Table: "x"})
	})
}

func TestPublic_MethodRejectsNonFunc(t *testing.T) {
	requirePanicsContaining(t, "expected a method expression", func() {
		Method(42).Add(DbAnnotation{Table: "x"})
	})
}

// ---------------------------------------------------------------------------
// Interface methods
// ---------------------------------------------------------------------------

func TestPublic_MethodInterfaceAddGetAll(t *testing.T) {
	Method(Repository.List).Add(DbAnnotation{Table: "repo_list"})

	// read via the expression and via the reflect/reader form: same target.
	got := Get[DbAnnotation](Method(Repository.List))
	requireLen(t, got, 1)
	requireEqual(t, "repo_list", got[0].Table)

	h, err := ReflectMethod(reflect.TypeFor[Repository](), "List")
	if err != nil {
		t.Fatalf("ReflectMethod: %v", err)
	}
	requireLen(t, Get[DbAnnotation](h), 1)
}

func TestPublic_MethodInterfaceVsConcreteAreSeparate(t *testing.T) {
	Method(Repository.Find).Add(DbAnnotation{Table: "iface_find"})
	Method(ListService.List).Add(DbAnnotation{Table: "concrete_list"})

	iface := Get[DbAnnotation](Method(Repository.Find))
	requireLen(t, iface, 1)
	requireEqual(t, "iface_find", iface[0].Table)

	concrete := Get[DbAnnotation](Method(ListService.List))
	requireLen(t, concrete, 1)
	requireEqual(t, "concrete_list", concrete[0].Table)
}

func TestPublic_MethodAnonymousInterface(t *testing.T) {
	type anon = interface{ Ping() string }
	Method(anon.Ping).Add(DbAnnotation{Table: "anon_ping"})

	// An independently-written identical anonymous interface is the same reflect.Type, so it
	// addresses the same target.
	at := reflect.TypeOf((*interface{ Ping() string })(nil)).Elem()
	h, err := ReflectMethod(at, "Ping")
	if err != nil {
		t.Fatalf("ReflectMethod: %v", err)
	}
	got := Get[DbAnnotation](h)
	requireLen(t, got, 1)
	requireEqual(t, "anon_ping", got[0].Table)
}

func TestPublic_ReflectMethodReaderLoop(t *testing.T) {
	// Repository.Find and Repository.List are annotated above; iterate the interface and read.
	it := reflect.TypeFor[Repository]()
	seen := map[string]string{}
	for i := 0; i < it.NumMethod(); i++ {
		name := it.Method(i).Name
		h, err := ReflectMethod(it, name)
		if err != nil {
			t.Fatalf("ReflectMethod(%q): %v", name, err)
		}
		if db := Get[DbAnnotation](h); len(db) == 1 {
			seen[name] = db[0].Table
		}
	}
	requireEqual(t, "iface_find", seen["Find"])
	requireEqual(t, "repo_list", seen["List"])
}

func TestPublic_GetOnUnannotatedMethodIsEmpty(t *testing.T) {
	// Service.Save is annotated, but its annotations are DbAnnotation/MethodOnly, not Http.
	requireLen(t, Get[HttpAnnotation](Method(Service.Save)), 0)
}

func TestTargetKind_StringMethod(t *testing.T) {
	requireEqual(t, "method", TargetKindMethod.String())
}
