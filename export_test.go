package annotate

import "github.com/cardinalby/go-annotate/internal/registry"

// AddTo lets the tests of package annotate_test add annotations to a private registry r, with
// the same rules as the public functions.
func AddTo(r *registry.Registry, t registry.Target, annotations ...any) {
	add(r, t, annotations)
}
