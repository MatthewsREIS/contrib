package entgql

import (
	"testing"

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
