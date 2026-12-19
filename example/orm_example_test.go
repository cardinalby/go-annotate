package example

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-annotate/example/orm"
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

	if objType.Kind() != reflect.Struct {
		return fmt.Errorf("%s is not a struct", objType)
	}

	table, ok := annotated.ReflectType(objType).GetOne[orm.TableAnnotation]()
	if !ok {
		return fmt.Errorf("type %s has no orm.Table annotation", objType)
	}

	var columns, placeholders []string
	var args []any
	for _, field := range reflect.VisibleFields(objType) {
		target, _ := annotated.ReflectField(objType, field)
		col, ok := target.GetOne[orm.ColumnAnnotation]()
		if !ok {
			continue
		}
		columns = append(columns, col.Name)
		placeholders = append(placeholders, "?")
		args = append(args, value.FieldByIndex(field.Index).Interface())
	}

	// query with placeholders and values separately
	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		table.Name,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	fmt.Println("Query and args to execute:")
	fmt.Println(query)
	bytes, _ := json.MarshalIndent(args, "", "  ")
	fmt.Println(string(bytes))
	return nil
}
