## Purpose

The example package shows typical uses of annotations.

### Annotated user model

[user.go](./user.go) has a simple user model. It annotates the `User` type with `annotate.Type`
and its fields with `annotate.FieldsOf`.

The examples find the annotated fields with a loop over `reflect.VisibleFields` and read the
annotations of each field with `annotated.ReflectField`.

### 1. [validate_example_test.go](./validate_example_test.go)

The annotations of the `validators` package are also validators: they have a `Validate` method.
The example reads the field annotations by the `Validator` interface and calls them. A struct tag
can only hold a string, so with tags you need extra code that maps each tag to a validator.

### 2. [introspect_example_test.go](./introspect_example_test.go)

The validator annotations also have an `Introspect` method. It describes the validation rules, so
they can be sent to a frontend application.

### 3. [orm_example_test.go](./orm_example_test.go)

The `Table` and `Column` annotations of the `orm` package are added to the same model type and its
fields. The example builds an "INSERT" SQL statement from these annotations.
