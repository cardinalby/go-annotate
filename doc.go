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
// Annotate a struct, its fields and its methods in one Struct call:
//
//	var _ = annotate.Struct(func(u *User, a *annotate.StructAnnotator) {
//		a.Type(orm.Table("users"))
//		a.Field(&u.Name, orm.Column("name"), validators.MaxLen(50))
//	})
//
//	var _ = annotate.Struct(func(api *UserAPI, a *annotate.StructAnnotator) {
//		a.Method((*UserAPI).Get, Route("GET /users/{id}"), Role("admin"))
//	})
//
// A Struct call annotates only what the struct declares. Annotate other targets with Type, Field
// and Method:
//
//	var _ = annotate.Type[Status](EnumAnnotation{})
//	var _ = annotate.Method(GitHubAPI.ListRepos, Route("GET /users/{user}/repos"))
//
// Field annotates a struct field by a reference from github.com/cardinalby/go-fieldsx. Type,
// Field and Method can also annotate targets declared in other packages, for example the structs
// made by a code generator, where you can not add struct tags.
//
// A target may be annotated by several calls, also from several packages: the annotations are
// added after the ones it already has. An annotation type that is not Repeatable may be on a
// target only once, over all calls.
//
// Add annotations before the program reads them: in an init function or in a package-level
// variable. Each function returns the annotated target of package annotated, so the result can
// be read at once.
//
// # Generic types
//
// Each instantiation of a generic type is a target of its own: Box[int] and Box[string] are
// annotated separately, and their fields and methods too.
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
// program starts. A call that panics adds none of its annotations (in a Struct callback, the
// calls before it have already added theirs).
package annotate
