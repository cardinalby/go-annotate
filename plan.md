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
    DbTable string
}

type HttpAnnotation struct {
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
    annotate.Type[User](
		DbAnnotation{DbTable: "users"},
		HttpAnnotation{ResourceType: ResourceTypeUser}, 
    )
    annotate.Type[Order](
        DbAnnotation{DbTable: "orders"},
        HttpAnnotation{ResourceType: ResourceTypeOrder},
    )
}

func main() {
    m := getAnyModel()
	// returns empty annotation if not found
	var a []DbAnnotation = annotate.GetForType[DbAnnotation](m)
	var h []HttpAnnotation = annotate.GetForType[HttpAnnotation](m)
	
	// build a catalog
	var dbCatalog map[reflect.Type][]DbAnnotation = annotate.FindTypesWith[DbAnnotation]()
}
```

## Struct field annotations

```go
type DbFieldAnnotation struct {
    DbColumn string
}

type ValidationAnnotation interface {
    Validate(value any) error
}

type StrValidatorAnnotation struct {
    MaxLength int
}

func (a StrValidatorAnnotation) Validate(value any) error {
    // impl later
	return nil
}

type IntValidatorAnnotation struct {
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
    // I want to find a compact way to point to a field of a struct in a type-safe way (not using string name)
    // so that IDE can highlight it and refactor it if needed. I can imagine the following syntax:
    annotate.StructFields(func (u *User) map[annotate.Field]any {
        return map[any][]any { 
			// can use field pointer to identify the field
			// can pass array or single annotation
            &u.Id: []any{
				DbFieldAnnotation{DbColumn: "id"}, 
				StrValidatorAnnotation{MaxLength: 36},
            },
			// single annotation
            &u.Name: DbFieldAnnotation{DbColumn: "name"},
			// alternative way, not safe for refactoring but more compact
			"Age": DbFieldAnnotation{DbColumn: "age"}
        }
    })
}

func main() {
    
}

```