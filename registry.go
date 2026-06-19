package annotate

import (
	"fmt"
	"reflect"
	"slices"
	"sync"

	"cardinalby/go-annotate/internal/reflectx"
)

// we don't expect too many annotations on a single target, so we can use a simple slice here
type annotationsCollection []Annotation

// pointer receiver, modifies the slice in place
func (c *annotationsCollection) add(
	a Annotation,
	aType reflect.Type,
	isRepeatable bool,
) annotationsCollection {
	if !isRepeatable {
		for _, existing := range *c {
			if reflect.TypeOf(existing) == aType {
				panic(fmt.Sprintf("annotation of type %s cannot be applied multiple times", aType))
			}
		}
	}
	*c = append(*c, a)
	return *c
}

// Registry stores the annotations applied to types (and, in future, fields) and the memoized
// per-annotation-type configs. It is safe for concurrent use. Create one with NewRegistry, or use the
// global registry via the G-suffixed package functions.
type Registry struct {
	mu sync.RWMutex
	// annotation type -> config
	annotationConfigs map[reflect.Type]AnnotationConfig
	// targetType -> annotationType -> annotation
	typeAnnotations map[reflect.Type]annotationsCollection
}

// NewRegistry creates a new empty registry
func NewRegistry() *Registry {
	return &Registry{
		// annotation type -> config
		annotationConfigs: make(map[reflect.Type]AnnotationConfig),
		// targetType -> list of annotations applied to that type
		typeAnnotations: make(map[reflect.Type]annotationsCollection),
	}
}

func (r *Registry) getAnnotationConfig(a Annotation, aType reflect.Type) AnnotationConfig {
	if cfg, ok := r.annotationConfigs[aType]; ok {
		return cfg
	}
	cfg := a.AnnotationConfig()
	r.annotationConfigs[aType] = cfg
	return cfg
}

// entry point call
func addTypeAnnotations[T any](r *Registry, annotations ...Annotation) {
	targetType := reflect.TypeFor[T]()

	r.mu.Lock()
	defer r.mu.Unlock()

	coll := r.typeAnnotations[targetType]
	for _, annotation := range annotations {
		if annotation == nil {
			panic("nil annotation cannot be applied")
		}
		aType := reflect.TypeOf(annotation)
		cfg := r.getAnnotationConfig(annotation, aType)
		if cfg.Ignore {
			continue
		}
		if !cfg.isTargetAllowed(AnnotationTargetType) {
			panic(fmt.Sprintf("annotation of type %s cannot be applied to types", aType))
		}
		if !cfg.isTargetTypeAllowed(targetType) {
			panic(fmt.Sprintf("annotation of type %s cannot be applied to target type %s", aType, targetType))
		}
		r.typeAnnotations[targetType] = coll.add(annotation, aType, cfg.Repeatable)
	}
}

// entry point call
func getAllTypeAnnotations[T any](r *Registry) []Annotation {
	targetType := reflect.TypeFor[T]()
	r.mu.RLock()
	defer r.mu.RUnlock()
	return getAllReflectTypeAnnotations(r, targetType)
}

func getAllReflectTypeAnnotations(r *Registry, targetType reflect.Type) []Annotation {
	return slices.Clone(r.typeAnnotations[targetType])
}

// entry point call
func getSpecificTypeAnnotations[T any, A Annotation](r *Registry) []A {
	targetType := reflect.TypeFor[T]()
	aType := reflect.TypeFor[A]()
	r.mu.RLock()
	defer r.mu.RUnlock()
	return getSpecificReflectTypeAnnotations[A](r, targetType, aType)
}

func getSpecificReflectTypeAnnotations[A Annotation](r *Registry, targetType reflect.Type, aType reflect.Type) []A {
	coll := r.typeAnnotations[targetType]
	var result []A
	for _, annotation := range coll {
		if reflectx.TypeIs(reflect.TypeOf(annotation), aType) {
			typedAnnotation, ok := annotation.(A)
			if ok {
				result = append(result, typedAnnotation)
			} else {
				// should never happen and verified by tests
				panic(fmt.Sprintf("annotation of type %s is not of expected type %s", reflect.TypeOf(annotation), aType))
			}
		}
	}
	return result
}

// entry point call
func findTypeAnnotationsByAnnotationType[A Annotation](r *Registry) (result map[reflect.Type][]A) {
	aType := reflect.TypeFor[A]()

	r.mu.RLock()
	defer r.mu.RUnlock()

	result = make(map[reflect.Type][]A)
	for targetType := range r.typeAnnotations {
		if foundForType := getSpecificReflectTypeAnnotations[A](r, targetType, aType); len(foundForType) > 0 {
			result[targetType] = foundForType
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}
