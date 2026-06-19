golang lacks annotations for types (structs) and fields (struct fields). Existing field annotations
are not typed (basically a string) and the syntax is not highlighted in ide and now forced in compile time.

But It's needed for different introspection purposes.

I want to implement typed way of adding annotations to structs and fields (maybe also to other types like interfaces
or custom types) using global registry hidden in the lib. 

I can imagine the following syntax for struct annotations:

```go
import "github.com/cardinalby/go-annotate"

type ResourceType string

const (
    ResourceTypeUser  ResourceType = "user"
    ResourceTypeOrder ResourceType = "order"
)

type DbAnnotation struct {
    annotate.DefaultAnnotation // provides the default AnnotationConfig() so it satisfies annotate.Annotation
    DbTable string
}

type HttpAnnotation struct {
    annotate.DefaultAnnotation
    ResourceType ResourceType
}

func init() {
	// forces internal registry to create an internal search map for DbAnnotations
	// that will optimize annotate.TypesWith[DbAnnotation]() search later
	// TODO: will be added in next version
	annotate.IndexTypesWith[DbAnnotation]()
}

// --- can be another package

type User struct {
	Id string
    Name string
}

type Order struct {
    Id string
	Amount float64
}

func init() {
    // global-registry variants carry a G suffix and take no registry arg
    annotate.TypeG[User](
		DbAnnotation{DbTable: "users"},
		HttpAnnotation{ResourceType: ResourceTypeUser}, 
    )
    annotate.TypeG[Order](
        DbAnnotation{DbTable: "orders"},
        HttpAnnotation{ResourceType: ResourceTypeOrder},
    )
}

func main() {
	// the target type is a type parameter, not a value; returns nil if none found
	var a []DbAnnotation = annotate.GetForTypeG[User, DbAnnotation]()
	var h []HttpAnnotation = annotate.GetForTypeG[User, HttpAnnotation]()
	
	// build a catalog
	var dbCatalog map[reflect.Type][]DbAnnotation = annotate.FindTypesWithG[DbAnnotation]()
}
```

## Struct field annotations

```go
type DbFieldAnnotation struct {
    annotate.DefaultAnnotation
    DbColumn string
}

// A field annotation may be requested via an interface it implements. The interface must
// embed annotate.Annotation so that implementers satisfy the registry's contract.
type ValidationAnnotation interface {
    annotate.Annotation
    Validate(value any) error
}

type StrValidatorAnnotation struct {
    annotate.DefaultAnnotation
    MaxLength int
}

func (a StrValidatorAnnotation) Validate(value any) error {
    // impl later
	return nil
}

type IntValidatorAnnotation struct {
    annotate.DefaultAnnotation
    Max int
}

func (a IntValidatorAnnotation) Validate(value any) error {
    // impl later
    return nil
}

type User struct {
	Id string
    Name string
	Age int
}

func init() {
    // a way to point to a field of a struct in a type-safe way
    // so that the IDE can highlight/refactor it, plus optional name- or index-based ways.
    // StructFieldsG is the planned global variant; StructFields(registry, ...) already exists.
	annotate.StructFieldsG(func(p structs.FieldsProbe[User]) annotate.FieldAnnotationsOf[User] {
        return annotate.FieldAnnotationsOf[User]{
			p.Name("Id"): {
				DbFieldAnnotation{DbColumn: "id"},
				StrValidatorAnnotation{MaxLength: 36},
            },
            p.Ptr(&p.V.Name): {DbFieldAnnotation{DbColumn: "name"}},
            p.Index(2):       {DbFieldAnnotation{DbColumn: "age"}},
        }
    })
}

func main() {

}

```