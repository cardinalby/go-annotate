package reflectx

import (
	"reflect"
	"strings"
	"testing"
)

// concreteMethodFromExpr identifies a method by its code pointer. reflect's docs warn that a
// func's Pointer is not a reliable identity: a toolchain may merge methods with identical code
// into one function (identical-code folding), and then several methods of one receiver share a
// pointer. MethodFromExpr must then return an error and never resolve to another method.
//
// The gc toolchain does not merge methods, so here every expression resolves to its own method.
// icfProbe declares many empty methods, the most identical bodies possible, to make the test
// meaningful on a toolchain that does merge.
type icfProbe struct{}

func (icfProbe) M00() {}
func (icfProbe) M01() {}
func (icfProbe) M02() {}
func (icfProbe) M03() {}
func (icfProbe) M04() {}
func (icfProbe) M05() {}
func (icfProbe) M06() {}
func (icfProbe) M07() {}
func (icfProbe) M08() {}
func (icfProbe) M09() {}

// icfMethods are the same methods as expressions, in the order of the method set.
var icfMethods = []any{
	icfProbe.M00, icfProbe.M01, icfProbe.M02, icfProbe.M03, icfProbe.M04,
	icfProbe.M05, icfProbe.M06, icfProbe.M07, icfProbe.M08, icfProbe.M09,
}

func TestMethodFromExpr_SharedCodePointerIsNeverResolvedWrong(t *testing.T) {
	rt := reflect.TypeOf(icfProbe{})

	// how many methods of the receiver have each code pointer
	sharedBy := map[uintptr]int{}
	for i := 0; i < rt.NumMethod(); i++ {
		sharedBy[rt.Method(i).Func.Pointer()]++
	}

	for i, expr := range icfMethods {
		want := rt.Method(i) // M00..M09 sort in declaration order
		_, m, err := MethodFromExpr(expr)
		if sharedBy[want.Func.Pointer()] > 1 {
			if err == nil {
				t.Fatalf("%s shares its code pointer with another method, but resolved to %s "+
					"with no error", want.Name, m.Name)
			}
			continue
		}
		if err != nil {
			t.Fatalf("MethodFromExpr(%s): %v", want.Name, err)
		}
		if m.Name != want.Name {
			t.Fatalf("expression for %s resolved to %s", want.Name, m.Name)
		}
	}
}

func TestAmbiguousMethodError(t *testing.T) {
	rt := reflect.TypeOf(icfProbe{})
	err := ambiguousMethodError(rt, reflect.TypeOf(icfProbe.M00), []reflect.Method{rt.Method(0), rt.Method(1)})
	for _, part := range []string{"func(reflectx.icfProbe)", "reflectx.icfProbe (M00, M01)", "can not be identified"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("error %q does not contain %q", err, part)
		}
	}
}
