package example

import (
	"cardinalby/go-annotate"
	"cardinalby/go-annotate/example/orm"
	"cardinalby/go-annotate/example/validators"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	Sex  string `json:"sex"`
}

// With built-in tags it would be like this:
//
// type User struct {
// 	   Name string `json:"name" orm:"column(name)" validate:"max=50"`
// 	   Age  int    `json:"age" orm:"column(age)" validate:"required,max=150"`
//     Sex  string `json:"sex" orm:"column(sex)" validate:"in=male|female"`
// }

func init() {
	annotate.Type[User]().Add(
		orm.Table("users"),
	)

	f := annotate.FieldsOf[User]()
	f.Ptr(&f.P.Name,
		orm.Column("name"),
		validators.MaxLen(50),
	)
	f.Ptr(&f.P.Age,
		orm.Column("age"),
		validators.Required(),
		validators.Max(150),
	)
	f.Ptr(&f.P.Sex,
		orm.Column("sex"),
		validators.In("male", "female"),
	)

	// f.Ptr(&f.P.Name, orm.Table(""))   // won't compile, not a FieldAnnotation
}
