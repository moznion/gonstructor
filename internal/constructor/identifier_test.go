package constructor

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	g "github.com/moznion/gowrtr/generator"
)

func keywordFields() []*Field {
	return []*Field{
		{FieldName: "Type", FieldType: "string"},
		{FieldName: "Range", FieldType: "int"},
		{FieldName: "Type_", FieldType: "bool"},
		{FieldName: "Name", FieldType: "string"},
		{FieldName: "func", FieldType: "int"},
		{FieldName: "Ignored", FieldType: "int", ShouldIgnore: true},
	}
}

func generateSource(t *testing.T, stmt g.Statement) string {
	t.Helper()
	root := g.NewRoot(g.NewPackage("demo"), g.NewNewline(), stmt)
	src, err := root.Generate(0)
	if err != nil {
		t.Fatalf("generated code is not valid Go: %v", err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "gen.go", src, parser.AllErrors); err != nil {
		t.Fatalf("generated code does not parse: %v\n%s", err, src)
	}
	return src
}

func TestAllArgsConstructorWithKeywordFieldNames(t *testing.T) {
	gen := &AllArgsConstructorGenerator{
		TypeName: "Foo",
		Fields:   keywordFields()[:4],
	}
	src := generateSource(t, gen.Generate(0))
	for _, want := range []string{"type_ string", "range_ int", "type__ bool", "Type: type_", "Range: range_", "Type_: type__"} {
		if !strings.Contains(src, want) {
			t.Errorf("generated constructor does not contain %q:\n%s", want, src)
		}
	}
}

func TestBuilderWithKeywordFieldNames(t *testing.T) {
	gen := &BuilderGenerator{
		TypeName: "Foo",
		Fields:   keywordFields()[:2],
	}
	src := generateSource(t, gen.Generate(0))
	for _, want := range []string{"b.type_ = type_", "b.range_ = range_", "Type: b.type_", "Range: b.range_"} {
		if !strings.Contains(src, want) {
			t.Errorf("generated builder does not contain %q:\n%s", want, src)
		}
	}
}
