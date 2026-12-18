package annotated_test

import (
	"reflect"
	"testing"

	"github.com/cardinalby/go-annotate"
	"github.com/cardinalby/go-annotate/annotated"
	"github.com/cardinalby/go-fieldsx"
)

type benchStruct struct{ Name string }
type benchSvc struct{}

func (benchSvc) Run() {}

type benchCase struct {
	name string
	fn   func()
}

func benchCases() []benchCase {
	ref, _ := fieldsx.ByNameFor[benchStruct]("Name")
	if len(annotated.Field(ref).GetAll[any]()) == 0 {
		annotate.Struct(func(s *benchStruct, a *annotate.StructAnnotator) {
			a.Type(DbAnnotation{}, StrValidatorAnnotation{}, IntValidatorAnnotation{})
			a.Field(&s.Name, DbAnnotation{}, StrValidatorAnnotation{}, IntValidatorAnnotation{})
		})
		annotate.Method(benchSvc.Run, DbAnnotation{})
	}
	svcType := reflect.TypeFor[benchSvc]()
	return []benchCase{
		{"Field/GetOne_concrete", func() { _, _ = annotated.Field(ref).GetOne[DbAnnotation]() }},
		{"Field/GetOne_interface", func() { _, _ = annotated.Field(ref).GetOne[Validator]() }},
		{"Field/GetAll_concrete", func() { _ = annotated.Field(ref).GetAll[DbAnnotation]() }},
		{"Field/GetAll_interface", func() { _ = annotated.Field(ref).GetAll[Validator]() }},
		{"Field/GetOne_no_match", func() { _, _ = annotated.Field(ref).GetOne[HttpAnnotation]() }},
		{"Type/GetOne_concrete", func() { _, _ = annotated.Type[benchStruct]().GetOne[DbAnnotation]() }},
		{"Type/GetAll_interface", func() { _ = annotated.Type[benchStruct]().GetAll[Validator]() }},
		{"Method/ReflectMethod+GetOne", func() {
			h, _ := annotated.ReflectMethod(svcType, "Run")
			_, _ = h.GetOne[DbAnnotation]()
		}},
	}
}

func BenchmarkRead(b *testing.B) {
	for _, c := range benchCases() {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				c.fn()
			}
		})
	}
}

func BenchmarkReadParallel(b *testing.B) {
	for _, c := range benchCases() {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					c.fn()
				}
			})
		})
	}
}
