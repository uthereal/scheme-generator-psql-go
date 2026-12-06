package ast_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

func TestRelationBelongsTo_ToQueryRelationType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		rel  ast.RelationBelongsTo
		want string
	}{
		{
			name: "formats belongs to relation type",
			rel: ast.RelationBelongsTo{
				ParentModel:  "Post",
				ChildModel:   "AuthUser",
				ChildMutator: "AuthUserMutator",
			},
			want: "relation.BelongsTo[\n\t\t\t\tPost,\n\t\t\t\tAuthUser,\n\t\t\t\tAuthUserMutator,\n\t\t\t]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.rel.ToQueryRelationType())
		})
	}
}

func TestRelationHasOne_ToQueryRelationType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		rel  ast.RelationHasOne
		want string
	}{
		{
			name: "formats has one relation type",
			rel: ast.RelationHasOne{
				ParentModel:  "User",
				ChildModel:   "AuthProfile",
				ChildMutator: "AuthProfileMutator",
			},
			want: "relation.HasOne[\n\t\t\t\tUser,\n\t\t\t\tAuthProfile,\n\t\t\t\tAuthProfileMutator,\n\t\t\t]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.rel.ToQueryRelationType())
		})
	}
}

func TestRelationHasMany_ToQueryRelationType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		rel  ast.RelationHasMany
		want string
	}{
		{
			name: "formats has many relation type",
			rel: ast.RelationHasMany{
				ParentModel:  "Tenant",
				ChildModel:   "AuthUser",
				ChildMutator: "AuthUserMutator",
			},
			want: "relation.HasMany[\n\t\t\t\tTenant,\n\t\t\t\tAuthUser,\n\t\t\t\tAuthUserMutator,\n\t\t\t]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.rel.ToQueryRelationType())
		})
	}
}

func TestRelationBelongsToMany_ToQueryRelationType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		rel  ast.RelationBelongsToMany
		want string
	}{
		{
			name: "formats belongs to many relation type",
			rel: ast.RelationBelongsToMany{
				ParentModel:  "Group",
				ChildModel:   "AuthUser",
				ChildMutator: "AuthUserMutator",
			},
			want: "relation.BelongsToMany[\n\t\t\t\tGroup,\n\t\t\t\tAuthUser,\n\t\t\t\tAuthUserMutator,\n\t\t\t]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.rel.ToQueryRelationType())
		})
	}
}
