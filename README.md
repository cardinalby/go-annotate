[![test](https://github.com/cardinalby/go-annotate/actions/workflows/test.yml/badge.svg)](https://github.com/cardinalby/go-annotate/actions/workflows/test.yml)
[![list](https://github.com/cardinalby/go-annotate/actions/workflows/list.yml/badge.svg)](https://github.com/cardinalby/go-annotate/actions/workflows/list.yml)

| annotate                                                                                                                                | annotated                                                                                                                                                   |
|-----------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [![Go Reference](https://pkg.go.dev/badge/github.com/cardinalby/go-annotate.svg)](https://pkg.go.dev/github.com/cardinalby/go-annotate) | [![Go Reference](https://pkg.go.dev/badge/github.com/cardinalby/go-annotate/annotated.svg)](https://pkg.go.dev/github.com/cardinalby/go-annotate/annotated) |

# go-annotate

Typed annotations for Go types, struct fields and methods.

**Go struct tags** are plain strings: there is no code completion and no type check for the tag
name or its value.

An annotation is a value of a struct type:
- the compiler checks its name and its arguments;
- it can have methods, so it can hold logic (a validator, a mapper);
- it can be added to types and methods, not only to fields;
- a wrong use is reported when the program starts, not when the tag is first read;
- it can be added to types of other packages, for example to structs made by a code generator,
  where you can not add struct tags.

```go
// ---- with struct tags ----
type User struct {
    Name string `orm:"column(name)" validate:"max=50"`
}
```

```go
// ---- with annotations ----
type User struct {
    Name string
}

func init() {
    // add annotations with package "annotate"
    annotate.FieldsOf(func(u *User, f *annotate.Fields) {
        f.Add(&u.Name, orm.Column("name"), validators.MaxLen(50))
    })
}
```

```go
// read annotations with package "annotated"
func printColumns(obj any) {
    t := reflect.TypeOf(obj)
    for _, field := range reflect.VisibleFields(t) {
        target, _ := annotated.ReflectField(t, field)
        if col, ok := target.GetOne[orm.ColumnAnnotation](); ok {
            // col is of type orm.ColumnAnnotation
            fmt.Println("field", field.Name, "column", col.Name)
        }
    }
}
```

## Install

```sh
go get github.com/cardinalby/go-annotate
```

It needs Go 1.27 or newer: the read API uses generic methods.

## Usage

### 1. Define annotation types

An annotation type is a struct that embeds a marker for each kind of target it is allowed on:
`TypeAnnotation`, `FieldAnnotation`, `MethodAnnotation`, or `Annotation` for all of them.

```go
type TableAnnotation struct {
    annotate.TypeAnnotation // allowed on a type only
    Name string
}

type ColumnAnnotation struct {
    annotate.FieldAnnotation // allowed on a field only
    Name string
}

type RouteAnnotation struct {
    annotate.MethodAnnotation // allowed on a method only
    Pattern string
}
```

The compiler rejects an annotation on a target of a wrong kind.

### 2. Annotate

There is one function for each kind of target: `Type` for types, `FieldsOf` for struct fields and
`Method` for methods.

```go
type User struct {
    Name string
    Age  int
}

var _ = annotate.Type[User](TableAnnotation{Name: "users"})

var _ = annotate.FieldsOf(func(u *User, f *annotate.Fields) {
    f.Add(&u.Name, ColumnAnnotation{Name: "name"})
    f.Add(&u.Age, ColumnAnnotation{Name: "age"})
})

type UserAPI struct{}

func (api *UserAPI) Get(w http.ResponseWriter, r *http.Request) {}

var _ = annotate.Method((*UserAPI).Get, RouteAnnotation{Pattern: "GET /users/{id}"})
```

`FieldsOf` names a field by its address in a probe value of the struct. It annotates only the
fields that the struct declares. Annotate a field that the struct gets from an embedded struct,
and a field of a nested struct, in a `FieldsOf` call for the struct that declares it.

The same functions annotate a type that is not a struct, an interface method, or a type of another
package (for example a struct made by a code generator):

```go
var _ = annotate.Type[Status](EnumAnnotation{})
var _ = annotate.Method(GitHubAPI.ListRepos, RouteAnnotation{Pattern: "GET /users/{user}/repos"})
```

A target can be annotated by several calls, also from several packages. An annotation type can be
on one target only once (over all calls), unless it is `Repeatable`.

### 3. Read

Read annotations with the `github.com/cardinalby/go-annotate/annotated` package. It can only read.

Get a target and read its annotations with `GetOne`, `GetAll` or `Has`:

```go
user := User{Name: "Ann", Age: 30}
t := reflect.TypeOf(user)

// the type is found at run time
table, ok := annotated.ReflectType(t).GetOne[TableAnnotation]() // {Name: "users"}, true

// the type is named in the code
hasTable := annotated.Type[User]().Has[TableAnnotation]() // true
all := annotated.Type[User]().GetAll[any]()               // all annotations of User
```

To find the annotated fields of a struct, loop over `reflect.VisibleFields`. It also lists the
fields promoted from embedded structs; they have the annotations of the struct that declares them.

```go
value := reflect.ValueOf(user)

for _, field := range reflect.VisibleFields(t) {
    target, _ := annotated.ReflectField(t, field)
    if col, ok := target.GetOne[ColumnAnnotation](); ok {
        fmt.Println(col.Name, "=", value.FieldByIndex(field.Index))
    }
}
```

The type argument may be an interface. Then you get the annotations that implement it:

```go
for _, field := range reflect.VisibleFields(t) {
    target, _ := annotated.ReflectField(t, field)
    for _, v := range target.GetAll[Validator]() {
        if err := v.Validate(value.FieldByIndex(field.Index).Interface()); err != nil {
            fmt.Println(field.Name, err)
        }
    }
}
```

To find the annotated methods of a type, loop over its methods. The method set of a pointer type
has the value-receiver and the pointer-receiver methods. For example, register the routes of a
controller:

```go
mux := http.NewServeMux()
api := reflect.ValueOf(&UserAPI{})
for i := range api.Type().NumMethod() {
    m, _ := annotated.ReflectMethod(api.Type(), api.Type().Method(i).Name)
    if route, ok := m.GetOne[RouteAnnotation](); ok {
        handler := api.Method(i).Interface().(func(http.ResponseWriter, *http.Request))
        mux.HandleFunc(route.Pattern, handler)
    }
}
```

There is no list of all annotated targets in the program. A reader gets the types it works with
from its user, for example with a registration call like `orm.Register[User]()`.

| Target | Annotate                                         | Read, named in the code          | Read, found at run time                     |
|--------|--------------------------------------------------|----------------------------------|---------------------------------------------|
| type   | `annotate.Type[T](...)`                          | `annotated.Type[T]()`            | `annotated.ReflectType(t)`                  |
| field  | `f.Add(&s.Name, ...)` in `annotate.FieldsOf`     | `annotated.Field(ref)` \*        | `annotated.ReflectField(structType, field)` |
| method | `annotate.Method(T.MethodName, ...)`             | `annotated.Method(T.MethodName)` | `annotated.ReflectMethod(t, name)`          |

\* `ref` is a field reference from [go-fieldsx](https://github.com/cardinalby/go-fieldsx).

### Optional features of an annotation type

- **Repeatable.** Embed `annotate.Repeatable` to allow several annotations of the type on one
  target.
- **Add hooks.** Implement `OnAddToType`, `OnAddToField` or `OnAddToMethod` to check that the
  annotation fits the target. An error makes the call that adds the annotation panic when the
  program starts.
- **Conditional.** Implement `AnnotationEnabled() bool` to turn the annotation off by a
  condition, for example outside of tests.

```go
// MaxAnnotation is allowed only on int fields
func (m MaxAnnotation) OnAddToField(f reflect.StructField) error {
    if f.Type.Kind() != reflect.Int {
        return fmt.Errorf("Max needs an int field, got %s", f.Type)
    }
    return nil
}
```

## Generics

All instantiations of a generic type are one target, like they have the same struct tags. The
same is true for its fields and methods. Annotate a generic type through any instantiation, for
example with `any` as the type argument, and read the annotations through any other one:

```go
// Model is a base of ORM entities with an ID of any type.
type Model[ID any] struct {
    ID        ID
    CreatedAt time.Time
}

var _ = annotate.FieldsOf(func(m *Model[any], f *annotate.Fields) {
    f.Add(&m.ID, ColumnAnnotation{Name: "id"})
    f.Add(&m.CreatedAt, ColumnAnnotation{Name: "created_at"})
})

type Order struct {
    Model[int64] // ID and CreatedAt have the annotations added through Model[any]
    Total int
}
```

The rules are the same as for other targets: calls through different instantiations add to the
same target, and an annotation type that is not `Repeatable` can be on it only once.

An add hook checks only the instantiation of the call: with `Model[any]`, a hook on `ID` sees the
type `any`. If a hook checks the field type, use a type argument that the hook accepts.

## When method annotations are useful

Go can not intercept a method call: when code calls `api.Get(w, r)`, nothing reads the
annotations of `Get`. So method annotations are useful only where a library finds methods by
reflection and calls them through reflect, or generates code from them:
- routers, RPC servers, CLI frameworks and tool servers that register the annotated methods of a
  struct;
- interceptors that know the receiver and the method name. For example, a gRPC interceptor can
  read a role annotation of the called method with
  `annotated.ReflectMethod(reflect.TypeOf(info.Server), methodName)`;
- runners of jobs, event handlers or tests that call the methods of a struct;
- code generators that run a program to read the annotations of interface methods and write a
  client.

If you register each method by hand (`mux.HandleFunc("GET /users/{id}", api.Get)`), keep the data
in that call: it needs no reflection.

## Limitations

- reflect does not tell which generic type an instantiation comes from, so it is found by the
  package and the type name. Two generic types with the same name in one package (only types
  declared inside functions can have one) share annotations if they also have the same fields and
  method names.
- A type defined from an instantiation (`type UserPage Page[User]`) is a new type: it does not
  share the annotations of `Page`.
- `FieldsOf` names a field by its address, so only exported fields of a struct of another package
  can be annotated.
- Only exported methods of concrete types can be annotated: reflect does not list unexported
  methods. Unexported methods of interfaces are supported.
- A method promoted from an embedded struct has the annotations of the method of that struct.
  This uses a detail of the gc compiler. If a future compiler changes it, promoted methods become
  separate targets; they never get the annotations of an unrelated method.
- Annotations are stored by value. An annotation type that implements an interface with a pointer
  receiver is not found when you read by that interface.
- Add annotations in `init` functions or in package-level variables, and read them from `main` or
  later.

## Examples and documentation

- [example](example): a small ORM mapping, a validator and rules introspection built with
  annotations.
- API reference: [annotate](https://pkg.go.dev/github.com/cardinalby/go-annotate) (define and add),
  [annotated](https://pkg.go.dev/github.com/cardinalby/go-annotate/annotated) (read)
