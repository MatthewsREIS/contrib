package entgql

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"
	"github.com/stretchr/testify/require"
)

func orderAnnotation(names ...string) gen.Annotations {
	return gen.Annotations{annotationName: map[string]any{"OrderField": names}}
}

func twoHopFixture(leadOrderFields ...string) *gen.Type {
	recordType := &gen.Type{
		Name: "RecordType",
		Fields: []*gen.Field{
			{Name: "name", Type: &field.TypeInfo{Type: field.TypeString}, Annotations: orderAnnotation("NAME")},
		},
	}
	contact := &gen.Type{
		Name: "Contact",
		Fields: []*gen.Field{
			{Name: "full_name", Type: &field.TypeInfo{Type: field.TypeString}, Annotations: orderAnnotation("FULL_NAME")},
		},
		Edges: []*gen.Edge{
			{
				Name:        "record_type",
				Type:        recordType,
				Unique:      true,
				Rel:         gen.Relation{Type: gen.M2O, Columns: []string{"record_type_id"}},
				Annotations: orderAnnotation("RECORD_TYPE_NAME"),
			},
			{
				Name:        "tags",
				Type:        recordType,
				Rel:         gen.Relation{Type: gen.O2M, Columns: []string{"contact_tags"}},
				Annotations: orderAnnotation("TAGS_NAME"),
			},
		},
	}
	return &gen.Type{
		Name: "Lead",
		Edges: []*gen.Edge{
			{
				Name:        "contact",
				Type:        contact,
				Unique:      true,
				Rel:         gen.Relation{Type: gen.M2O, Columns: []string{"lead_contact"}},
				Annotations: orderAnnotation(leadOrderFields...),
			},
		},
	}
}

func TestOrderFieldsTwoHop(t *testing.T) {
	terms, err := orderFields(twoHopFixture("CONTACT_FULL_NAME", "CONTACT_RECORD_TYPE_NAME"))
	require.NoError(t, err)
	require.Len(t, terms, 2)

	oneHop := terms[0]
	require.Nil(t, oneHop.Through)
	require.False(t, oneHop.IsTwoHopEdgeFieldTerm())
	require.True(t, oneHop.IsEdgeFieldTerm())
	require.Equal(t, "full_name", oneHop.Field.Name)

	twoHop := terms[1]
	require.True(t, twoHop.IsTwoHopEdgeFieldTerm())
	require.Equal(t, "contact", twoHop.Edge.Name)
	require.Equal(t, "record_type", twoHop.Through.Name)
	require.Equal(t, "RecordType", twoHop.Type.Name)
	require.Equal(t, "name", twoHop.Field.Name)
	varName, err := twoHop.VarName()
	require.NoError(t, err)
	require.Equal(t, "LeadOrderFieldContactRecordTypeName", varName)
	varField, err := twoHop.VarField()
	require.NoError(t, err)
	require.Equal(t, `"contact_record_type_name"`, varField)
}

func TestOrderFieldsTwoHopRejects(t *testing.T) {
	for _, name := range []string{"CONTACT_RECORD_TYPE_MISSING", "CONTACT_TAGS_NAME", "CONTACT_NOPE"} {
		t.Run(name, func(t *testing.T) {
			_, err := orderFields(twoHopFixture(name))
			require.ErrorContains(t, err, "was not found on its reference")
		})
	}
}

// testdata/twohop/order_test.go holds the assertions; it runs against code generated from testdata/twohop/schema.
func TestTwoHopOrderGeneratedCode(t *testing.T) {
	root, err := filepath.Abs("..")
	require.NoError(t, err)
	module := t.TempDir()
	copyFile := func(from, to string, edit func(string) string) {
		content, err := os.ReadFile(from)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(module, to), []byte(edit(string(content))), 0o600))
	}
	unchanged := func(content string) string { return content }
	copyFile("testdata/twohop/order_test.go", "order_test.go", unchanged)
	copyFile("../go.sum", "go.sum", unchanged)
	copyFile("../go.mod", "go.mod", func(content string) string {
		return strings.Replace(content, "module entgo.io/contrib\n", "module twohop\n", 1) +
			"\nrequire entgo.io/contrib v0.0.0\n\nreplace entgo.io/contrib => " + root + "\n"
	})

	extension, err := NewExtension(WithSplitGoFiles(true), WithWhereInputs(true))
	require.NoError(t, err)
	require.NoError(t, entc.Generate("./testdata/twohop/schema", &gen.Config{
		Target:  filepath.Join(module, "ent"),
		Package: "twohop/ent",
	}, entc.Extensions(extension)))

	command := exec.Command("go", "test", "-mod=mod", "./...")
	command.Dir = module
	output, err := command.CombinedOutput()
	require.NoError(t, err, "%s", output)
}
