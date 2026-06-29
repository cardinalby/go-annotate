package annotate

import (
	"fmt"
	"reflect"
	"slices"
	"sync"

	"cardinalby/go-annotate/internal/reflectx"
)

// target describes a single annotation target (a type, field or method) for the shared
// add/get registry routines. Exactly one of typ/field/method is set, identifying the kind and
// feeding the matching AnnotationConfig.Validate* hook.
type target struct {
	// key is the comparable identity of the target used as the storage map key:
	// reflect.Type for a type target, fieldsx.RefKey for a field target, methodKey for a method.
	key any
	// typ is set for type targets and passed to AnnotationConfig.ValidateType.
	typ reflect.Type
	// field is set for field targets and passed to AnnotationConfig.ValidateField.
	field *reflect.StructField
	// method is set for method targets and passed to AnnotationConfig.ValidateMethod.
	method *reflect.Method
	// desc is a human-readable target description used in panic messages, e.g. `type User`.
	desc string
}

// validate runs the Validate* hook matching the target's kind, if the annotation set one.
func (t target) validate(cfg AnnotationConfig) error {
	switch {
	case t.typ != nil && cfg.ValidateType != nil:
		return cfg.ValidateType(t.typ)
	case t.field != nil && cfg.ValidateField != nil:
		return cfg.ValidateField(*t.field)
	case t.method != nil && cfg.ValidateMethod != nil:
		return cfg.ValidateMethod(*t.method)
	}
	return nil
}

// annotationsCollection holds the annotations applied to a single target. A target carries
// few annotations, so a plain slice (preserving insertion order) is enough.
type annotationsCollection []any

// add appends a to the collection, panicking if a non-repeatable annotation of aType is already present.
func (c *annotationsCollection) add(a any, aType reflect.Type, isRepeatable bool) {
	if !isRepeatable {
		for _, existing := range *c {
			if reflect.TypeOf(existing) == aType {
				panic(fmt.Sprintf("annotation %s cannot be applied multiple times", aType))
			}
		}
	}
	*c = append(*c, a)
}

// registry stores the annotations applied to targets (types, fields and methods) and the memoized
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
func (r *registry) getAnnotationConfig(a any, aType reflect.Type) AnnotationConfig {
	configurable, ok := a.(Configurable)
	if !ok {
		return AnnotationConfig{}
	}
	if cfg, ok := r.annotationConfigs[aType]; ok {
		return cfg
	}
	cfg := configurable.AnnotationConfig()
	r.annotationConfigs[aType] = cfg
	return cfg
}

// add applies annotations to t, panicking if t was already annotated, if an annotation is nil,
// or if an annotation is not allowed on the target's type. Ignored annotations are skipped.
// Target-kind restrictions are enforced at compile time by the handles' typed Add methods.
func (r *registry) add(t target, annotations []any) {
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
		if err := t.validate(cfg); err != nil {
			panic(fmt.Sprintf("annotation %s cannot be applied to %s: %v", aType, t.desc, err))
		}
		coll.add(annotation, aType, cfg.Repeatable)
	}
	r.targets[t.key] = coll
}

// getAll returns a clone of all annotations applied to the target with the given key.
func (r *registry) getAll(key any) []any {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Clone(r.targets[key])
}

// getByType returns the annotations applied to the target with the given key whose type is aType,
// or that implement aType when aType is an interface.
func (r *registry) getByType(key any, aType reflect.Type) []any {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []any
	for _, annotation := range r.targets[key] {
		if reflectx.TypeIs(reflect.TypeOf(annotation), aType) {
			result = append(result, annotation)
		}
	}
	return result
}
