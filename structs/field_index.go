package structs

import (
	"reflect"
	"strconv"
	"strings"
)

type comparableFieldIndex interface {
	// index returns the field's index path. isSingle reports whether it is a single top-level
	// index (path has exactly one element), which lets callers use the cheaper Field(i) access
	// instead of FieldByIndex.
	index() (path []int, isSingle bool)
}

type fieldSingleIndex int

func (i fieldSingleIndex) index() ([]int, bool) {
	return []int{int(i)}, true
}

// fieldMultiIndex is a comparable string representation of a nested field's index path
type fieldMultiIndex string

func newFieldIndex(index []int) comparableFieldIndex {
	if len(index) == 1 {
		return fieldSingleIndex(index[0])
	}
	return newFieldMultiIndex(index)
}

// newFieldMultiIndex encodes a (possibly nested) field index path into a comparable string.
func newFieldMultiIndex(index []int) comparableFieldIndex {
	parts := make([]string, len(index))
	for i, n := range index {
		parts[i] = strconv.Itoa(n)
	}
	return fieldMultiIndex(strings.Join(parts, ","))
}

// index reverses newFieldMultiIndex. A fieldMultiIndex always holds a nested path (len >= 2),
// so isSingle is always false.
func (ip fieldMultiIndex) index() ([]int, bool) {
	parts := strings.Split(string(ip), ",")
	path := make([]int, len(parts))
	for i, p := range parts {
		path[i], _ = strconv.Atoi(p)
	}
	return path, false
}

func getStructFieldByIndex(structType reflect.Type, i comparableFieldIndex) reflect.StructField {
	index, isSingle := i.index()
	if isSingle {
		return structType.Field(index[0])
	}
	field := structType.FieldByIndex(index)
	// Type.FieldByIndex returns the leaf field whose Index is relative to its immediate parent;
	// restore the full path so promoted fields expose the same Index as FieldByName produced.
	field.Index = index
	return field
}

func getStructFieldValueByIndex(structValue reflect.Value, i comparableFieldIndex) reflect.Value {
	index, isSingle := i.index()
	if isSingle {
		return structValue.Field(index[0])
	}
	return structValue.FieldByIndex(index)
}
