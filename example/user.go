package example

import (
	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/example/orm"
	"github.com/cardinalby/go-annotate/example/validators"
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
	annotate.Struct(func(u *User, a *annotate.StructAnnotator) {
		a.Type(
			orm.Table("users"),
		)
		a.Field(&u.Name,
			orm.Column("name"),
			validators.MaxLen(50),
		)
		a.Field(&u.Age,
			orm.Column("age"),
			validators.Required(),
			validators.Max(150),
		)
		a.Field(&u.Sex,
			orm.Column("sex"),
			validators.In("male", "female"),
		)

		// a.Field(&u.Name, orm.Table(""))      // won't compile, not a field annotation
		// a.Field(&u.Name, validators.Max(5))  // panics at start: Max is for integer fields
		// a.Field(&u.Sex, validators.In(1, 2)) // panics at start: 1 is not a string
	})
}
