package parser

import (
	"testing"

	"github.com/pganalyze/pg_query_go/v6"
	"github.com/stretchr/testify/assert"
)

func TestPgQueryNodeToString(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		node *pg_query.Node
		want string
	}{
		{name: "nil node", node: nil, want: ""},
		{
			name: "string node",
			node: &pg_query.Node{
				Node: &pg_query.Node_String_{
					String_: &pg_query.String{Sval: "users"},
				},
			},
			want: "users",
		},
		{
			name: "string node with nil inner",
			node: &pg_query.Node{Node: &pg_query.Node_String_{}},
			want: "",
		},
		{
			name: "non-string node",
			node: &pg_query.Node{
				Node: &pg_query.Node_Integer{
					Integer: &pg_query.Integer{Ival: 42},
				},
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, pgQueryNodeToString(tt.node))
		})
	}
}

func TestPgQueryObjectToStrings(t *testing.T) {
	t.Parallel()
	strNode := func(val string) *pg_query.Node {
		return &pg_query.Node{
			Node: &pg_query.Node_String_{
				String_: &pg_query.String{Sval: val},
			},
		}
	}

	tests := []struct {
		name string
		node *pg_query.Node
		want []string
	}{
		{name: "nil node", node: nil, want: nil},
		{
			name: "list node with nil item skipped",
			node: &pg_query.Node{
				Node: &pg_query.Node_List{
					List: &pg_query.List{
						Items: []*pg_query.Node{
							strNode("auth"), nil, strNode("users"),
						},
					},
				},
			},
			want: []string{"auth", "users"},
		},
		{
			name: "string node",
			node: strNode("public"),
			want: []string{"public"},
		},
		{
			name: "type name node",
			node: &pg_query.Node{
				Node: &pg_query.Node_TypeName{
					TypeName: &pg_query.TypeName{
						Names: []*pg_query.Node{
							strNode("nexus"), strNode("status"),
						},
					},
				},
			},
			want: []string{"nexus", "status"},
		},
		{
			name: "unknown node type",
			node: &pg_query.Node{
				Node: &pg_query.Node_Integer{
					Integer: &pg_query.Integer{Ival: 1},
				},
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, pgQueryObjectToStrings(tt.node))
		})
	}
}

func TestExtractTypeSchemaAndName(t *testing.T) {
	t.Parallel()
	strNode := func(val string) *pg_query.Node {
		return &pg_query.Node{
			Node: &pg_query.Node_String_{
				String_: &pg_query.String{Sval: val},
			},
		}
	}

	tests := []struct {
		name       string
		typeName   *pg_query.TypeName
		wantSchema string
		wantName   string
	}{
		{
			name:       "empty names",
			typeName:   &pg_query.TypeName{},
			wantSchema: "",
			wantName:   "",
		},
		{
			name: "unqualified type",
			typeName: &pg_query.TypeName{
				Names: []*pg_query.Node{strNode("int4")},
			},
			wantSchema: "",
			wantName:   "int4",
		},
		{
			name: "pg_catalog schema stripped",
			typeName: &pg_query.TypeName{
				Names: []*pg_query.Node{
					strNode("pg_catalog"), strNode("varchar"),
				},
			},
			wantSchema: "",
			wantName:   "varchar",
		},
		{
			name: "custom schema preserved",
			typeName: &pg_query.TypeName{
				Names: []*pg_query.Node{
					strNode("auth"), strNode("role"),
				},
			},
			wantSchema: "auth",
			wantName:   "role",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sc, name := extractTypeSchemaAndName(tt.typeName)
			assert.Equal(t, tt.wantSchema, sc)
			assert.Equal(t, tt.wantName, name)
		})
	}
}
