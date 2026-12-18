// Package annotated reads the annotations of Go types, struct fields and methods. The annotations
// are defined and added with the package [github.com/cardinalby/go-annotate]. This package can
// only read them.
//
// # Get a target
//
// Type and Method name the target in the code. ReflectType, ReflectField and ReflectMethod find
// it at run time. Field takes a field reference from github.com/cardinalby/go-fieldsx. All ways
// give the same target:
//   - *T is the same target as T.
//   - A field belongs to the struct that declares it: a promoted field of an embedded struct is
//     the same target as the field in its own struct. See FieldTarget.
//   - A method belongs to the type that declares it: a method promoted from an embedded type is
//     the same target as the method of that type. A method that a struct gets from an embedded
//     interface belongs to the struct. See MethodTarget.
//   - Each instantiation of a generic type is a target of its own.
//
// # Read
//
// Read the annotations of a target with GetOne, GetAll or Has:
//
//	table, ok := annotated.ReflectType(reflect.TypeOf(obj)).GetOne[orm.TableAnnotation]()
//
// TypeTarget.IterateFieldsWith walks the annotated fields of one struct type:
//
//	v := reflect.ValueOf(obj)
//	for field, col := range annotated.ReflectType(v.Type()).IterateFieldsWith[orm.ColumnAnnotation]() {
//		fmt.Println(col.Name, "=", v.FieldByIndex(field.Index))
//	}
//
// TypeTarget.IterateMethodsWith walks the annotated methods of one type, for example to find the
// handlers of a controller.
//
// IterateTypesWith, IterateFieldsWith and IterateMethodsWith find all targets in the program that
// have an annotation of the given type.
//
// The type argument of the read functions may be an interface. Then they return the annotations
// that implement it:
//
//	validators := annotated.Field(ref).GetAll[Validator]()
//
// An annotation type that implements the interface with a pointer receiver is not found this
// way: annotations are stored by value.
//
// Annotations are added when the program starts (in init functions and package-level variables),
// so read them from main or later.
//
// # Errors
//
// Reading never panics: a target without annotations reads as empty. ReflectField and
// ReflectMethod report false if there is no such field or method. Only Method panics: if its
// argument is not a method expression, it is a mistake in the code.
package annotated
