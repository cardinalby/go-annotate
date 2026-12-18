package orm

import "github.com/cardinalby/go-annotate"

type TableAnnotation struct {
	annotate.TypeAnnotation
	Name string
}

func Table(name string) TableAnnotation {
	return TableAnnotation{
		Name: name,
	}
}

type ColumnAnnotation struct {
	annotate.FieldAnnotation
	Name string
}

func Column(name string) ColumnAnnotation {
	return ColumnAnnotation{
		Name: name,
	}
}
