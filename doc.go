// Package annotate defines annotation types and adds annotations to Go types, struct fields and
// methods. It does the job of struct tags, but an annotation is a normal Go value: the compiler
// checks its name and its arguments, and it can have methods.
//
// Read the annotations with the package [github.com/cardinalby/go-annotate/annotated].
//
// # Define an annotation type
//
// An annotation type is a struct that embeds a marker for each kind of target it is allowed on:
// TypeAnnotation, FieldAnnotation, MethodAnnotation, or Annotation for all of them. The compiler
// rejects an annotation on a target of a wrong kind.
//
//	type ColumnAnnotation struct {
//		annotate.FieldAnnotation
//		Name string
//	}
//
//	func Column(name string) ColumnAnnotation { return ColumnAnnotation{Name: name} }
//
// Embed Repeatable to allow several annotations of the type on one target. Implement Conditional
// to turn the annotation off by a condition. Implement an add hook to check the target.
//
// # Annotate
//
// There is one function for each kind of target:
//
//	var _ = annotate.Type[User](orm.Table("users"))
//
//	var _ = annotate.FieldsOf(func(u *User, f *annotate.Fields) {
//		f.Add(&u.Name, orm.Column("name"), validators.MaxLen(50))
//		f.Add(&u.Age, orm.Column("age"), validators.Required())
//	})
//
//	var _ = annotate.Method((*UserAPI).Get, Route("GET /users/{id}"), Role("admin"))
//
// FieldsOf annotates only the fields that the struct declares. A field that the struct gets from
// an embedded struct, or a field of a nested struct, is annotated in a FieldsOf call for the
// struct that declares it.
//
// Type, FieldsOf and Method can also annotate targets declared in other packages, for example
// the structs made by a code generator, where you can not add struct tags.
//
// A target may be annotated by several calls, also from several packages: the annotations are
// added after the ones it already has. An annotation type that is not Repeatable may be on a
// target only once, over all calls.
//
// Add annotations before the program reads them: in an init function or in a package-level
// variable. Each function returns the annotated target of package annotated (FieldsOf returns
// the target of the struct type), so the result can be read at once.
//
// There is no list of all annotated targets: a reader is given the types it works with, for
// example by a registration call like orm.Register[User]().
//
// # Generic types
//
// All instantiations of a generic type are one target, like they have the same struct tags. The
// same is true for its fields and its methods. Annotate them through any instantiation, for
// example with the type argument any, and read them through any other:
//
//	type Page[T any] struct {
//		Items []T
//		Limit int
//	}
//
//	var _ = annotate.FieldsOf(func(p *Page[any], f *annotate.Fields) {
//		f.Add(&p.Limit, validators.Max(100))
//	})
//
//	// a reader of Page[User] gets validators.Max(100) for Limit
//
// The rules are the same as for other targets: calls through different instantiations add to
// the same target, and an annotation type that is not Repeatable can be on it only once.
//
// An add hook sees the instantiation of the call. For a field whose type depends on a type
// parameter, it checks only that instantiation: with Page[any], a hook on Items sees []any. Use a
// type argument that the hooks of the annotations accept.
//
// A type declared inside a generic function is handled in the same way: it is one target for all
// instantiations of the function.
//
// reflect does not report the generic type of an instantiation, so it is found by the package
// path and the type name without type arguments. Two generic types with the same name in one
// package (possible only for types declared inside functions) share annotations if they also
// have the same kind, the same struct fields (names, tags, embedding) and the same method names.
//
// A type defined from an instantiation (type UserPage Page[User]) is a new type: it does not
// share the annotations of Page.
//
// # Add hooks
//
// An annotation may implement TypeAddHook, FieldAddHook or MethodAddHook to check that it fits
// the target. The hook is called when the annotation is added, once for each annotation, so it
// sees the values of this annotation. An error from the hook makes the call that adds the
// annotation panic, so a wrong use is reported when the program starts.
//
//	func (v MaxValidator) OnAddToField(f reflect.StructField) error {
//		if f.Type.Kind() != reflect.Int {
//			return fmt.Errorf("Max needs an int field, got %s", f.Type)
//		}
//		return nil
//	}
//
// Implement the hooks with a value receiver: annotations are stored by value, and adding an
// annotation with a pointer-receiver hook panics. A hook of a kind that the markers of the
// annotation do not allow is never called. A hook may read annotations.
//
// Annotations are stored by value, but a slice or a map in an annotation is shared with all
// readers: do not change it after the annotation is added.
//
// # Errors
//
// The functions of this package panic on a wrong use: it is a mistake in the code, found when the
// program starts. A call that panics adds none of its annotations (in a FieldsOf callback, the
// Add calls before it have already added theirs).
package annotate
