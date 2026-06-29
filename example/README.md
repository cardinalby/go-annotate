## Purpose

Example package demonstrates typical applications of annotations

### Annotated user model

[user.go](./user.go) contains a simple user model with annotations both for User type and
for its fields.

### 1. [validate_example_test.go](./validate_example_test.go)

Example `validators` in this package are used both as **validators** and **annotations**
(something that you can't achieve with built-in struct tags) and should map them additionally

### 2. [introspect_example_test.go](./introspect_example_test.go) 

Validators annotations also have `Introspect` method allowing us to expose our validation rules to 
a Frontend application.

### 3. [orm_example_test.go](./orm_example_test.go)

`Table` and `Column` annotations from `orm` package are applied to the same model
type and its fields. Example shows "INSERT" SQL statement generation based on these annotations.