package annotate

import (
	"fmt"
	"reflect"
	"slices"
	"sync"

	"cardinalby/go-annotate/internal/reflectx"
)

// target describes a single annotation target (a type or a field) for the shared
// add/get registry routines.
type target struct {
	// key is the comparable identity of the target used as the storage map key:
	// reflect.Type for a type target, fieldsx.RefKey for a field target.
	key any
	// kind is the target kind, matched against AnnotationConfig.RestrictToTargets.
	kind TargetKind
	// restrictType is the type checked against AnnotationConfig.RestrictToTypes:
	// the target type itself for a type target, the field's type for a field target,
	// the receiver type for a method target.
	restrictType reflect.Type
	// method is set for method targets and passed to AnnotationConfig.ValidateMethod.
	method *reflect.Method
	// desc is a human-readable target description used in panic messages, e.g. `type User`.
	desc string
}

// annotationsCollection holds the annotations applied to a single target. A target carries
// few annotations, so a plain slice (preserving insertion order) is enough.
type annotationsCollection []Annotation

// add appends a to the collection, panicking if a non-repeatable annotation of aType is already present.
func (c *annotationsCollection) add(a Annotation, aType reflect.Type, isRepeatable bool) {
	if !isRepeatable {
		for _, existing := range *c {
			if reflect.TypeOf(existing) == aType {
				panic(fmt.Sprintf("annotation %s cannot be applied multiple times", aType))
			}
		}
	}
	*c = append(*c, a)
}

// registry stores the annotations applied to targets (types and fields) and the memoized
// per-annotation-type configs. It is safe for concurrent use.
type registry struct {
	mu sync.RWMutex
	// annotation type -> memoized config
	annotationConfigs map[reflect.Type]AnnotationConfig
	// target key -> annotations applied to that target
	targets map[any]annotationsCollection
}

// newRegistry creates a new empty registry.
func newRegistry() *registry {
	return &registry{
		annotationConfigs: make(map[reflect.Type]AnnotationConfig),
		targets:           make(map[any]annotationsCollection),
	}
}

// getAnnotationConfig returns a's config, computing and memoizing it on first use.
// Must be called under the write lock.
func (r *registry) getAnnotationConfig(a Annotation, aType reflect.Type) AnnotationConfig {
	if cfg, ok := r.annotationConfigs[aType]; ok {
		return cfg
	}
	cfg := a.AnnotationConfig()
	r.annotationConfigs[aType] = cfg
	return cfg
}

// add applies annotations to t, panicking if t was already annotated, if an annotation is nil,
// or if an annotation is not allowed on the target's kind or type. Ignored annotations are skipped.
func (r *registry) add(t target, annotations ...Annotation) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.targets[t.key]; exists {
		panic(fmt.Sprintf("annotations already added to %s (add them all in a single call)", t.desc))
	}

	var coll annotationsCollection
	for _, annotation := range annotations {
		if annotation == nil {
			panic("nil annotation cannot be applied")
		}
		aType := reflect.TypeOf(annotation)
		cfg := r.getAnnotationConfig(annotation, aType)
		if cfg.Ignore {
			continue
		}
		if !cfg.isTargetAllowed(t.kind) {
			panic(fmt.Sprintf("annotation %s cannot be applied to %ss", aType, t.kind))
		}
		if !cfg.isTargetTypeAllowed(t.restrictType) {
			panic(fmt.Sprintf("annotation %s cannot be applied to %s", aType, t.desc))
		}
		if t.method != nil && cfg.ValidateMethod != nil {
			if err := cfg.ValidateMethod(*t.method); err != nil {
				panic(fmt.Sprintf("annotation %s rejected %s: %v", aType, t.desc, err))
			}
		}
		coll.add(annotation, aType, cfg.Repeatable)
	}
	r.targets[t.key] = coll
}

// getAll returns a clone of all annotations applied to the target with the given key.
func (r *registry) getAll(key any) []Annotation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Clone(r.targets[key])
}

// getByType returns the annotations applied to the target with the given key whose type is aType,
// or that implement aType when aType is an interface.
func (r *registry) getByType(key any, aType reflect.Type) []Annotation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []Annotation
	for _, annotation := range r.targets[key] {
		if reflectx.TypeIs(reflect.TypeOf(annotation), aType) {
			result = append(result, annotation)
		}
	}
	return result
}
