package reflectx

import (
	"reflect"
	"testing"
)

// This test targets a latent correctness risk in MethodFromExpr: concreteMethodFromExpr identifies
// a method by comparing code pointers (m.Func.Pointer() == pc) and returns the FIRST method in the
// receiver's method set whose pointer matches. reflect's docs warn that a func's Pointer value is
// not a reliable identity, and the linker may fold byte-identical functions to a single code
// pointer (identical-code folding). If two methods of the same receiver share a PC, MethodFromExpr
// resolves both expressions to whichever method NumMethod() lists first (methods are ordered
// lexicographically), silently annotating the wrong method.
//
// icfProbe declares many empty methods — the most trivially identical bodies possible (a bare
// return) — to maximize the chance the toolchain collapses some pair to a single code pointer.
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

// icfMethods are the same methods as expressions, for pointer inspection and resolution.
var icfMethods = []any{
	icfProbe.M00, icfProbe.M01, icfProbe.M02, icfProbe.M03, icfProbe.M04,
	icfProbe.M05, icfProbe.M06, icfProbe.M07, icfProbe.M08, icfProbe.M09,
}

func TestMethodFromExpr_PCCollisionResolvesWrongMethod(t *testing.T) {
	rt := reflect.TypeOf(icfProbe{})

	// Detect any two methods of the same receiver that fold to a single code pointer.
	byPC := map[uintptr]string{}
	var collisions [][2]string
	for i := 0; i < rt.NumMethod(); i++ {
		m := rt.Method(i)
		pc := m.Func.Pointer()
		t.Logf("%s pc=%#x", m.Name, pc)
		if prev, ok := byPC[pc]; ok {
			collisions = append(collisions, [2]string{prev, m.Name})
		} else {
			byPC[pc] = m.Name
		}
	}

	if len(collisions) == 0 {
		t.Skip("toolchain did not fold any identical method bodies to a shared code pointer; the " +
			"pointer-comparison risk in concreteMethodFromExpr is latent but not reproducible on this build")
	}

	// A collision is active: every method expression must still resolve to its own name. The bug
	// manifests when an expression resolves to the OTHER method sharing its pointer.
	for i, expr := range icfMethods {
		want := rt.Method(i).Name // M00..M09 sort in declaration order
		_, m, err := MethodFromExpr(expr)
		if err != nil {
			t.Fatalf("MethodFromExpr(%s): %v", want, err)
		}
		if m.Name != want {
			t.Fatalf("BUG reproduced: expression for %q resolved to %q (PC collision); "+
				"concreteMethodFromExpr returns the first pointer match instead of the right method",
				want, m.Name)
		}
	}
	t.Fatalf("PC collisions present (%v) yet all expressions resolved correctly — "+
		"reconsider the reproduction strategy", collisions)
}
