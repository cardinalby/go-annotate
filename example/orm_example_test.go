package example

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"cardinalby/go-annotate"
	"cardinalby/go-annotate/example/orm"

	"github.com/cardinalby/go-fieldsx"
)

func TestOrmExample(t *testing.T) {
	if err := SaveToDB(User{Name: "John Doe", Age: 42, Sex: "male"}); err != nil {
		t.Fatal(err)
	}
	// INSERT INTO users (name, age, sex) VALUES (?, ?, ?)
	// [
	//   "John Doe",
	//   42,
	//   "male"
	// ]
}

func SaveToDB(obj any) error {
	if obj == nil {
		return errors.New("cannot save nil object to database")
	}
	value := reflect.ValueOf(obj)
	objType := value.Type()

	tables := annotate.Get[orm.TableAnnotation](annotate.ReflectType(objType))
	if len(tables) == 0 {
		return fmt.Errorf("type %s has no orm.Table annotation", objType)
	}

	refs, err := fieldsx.Refs(objType)
	if err != nil {
		return fmt.Errorf("%s is not a struct", objType)
	}

	var columns, placeholders []string
	var args []any
	for ref := range refs {
		cols := annotate.Get[orm.ColumnAnnotation](annotate.Field(ref))
		if len(cols) == 0 {
			continue
		}
		columns = append(columns, cols[0].Name)
		placeholders = append(placeholders, "?")
		args = append(args, value.FieldByIndex(ref.Index().Path()).Interface())
	}

	// query with placeholders and values separately
	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		tables[0].Name,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	fmt.Println("Query and args to execute:")
	fmt.Println(query)
	bytes, _ := json.MarshalIndent(args, "", "  ")
	fmt.Println(string(bytes))
	return nil
}
