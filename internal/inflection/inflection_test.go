package inflection_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-generator-psql-go/internal/inflection"
)

func TestSingular(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "nexus stays nexus", input: "nexus", want: "nexus"},
		{name: "nexuses becomes nexus", input: "nexuses", want: "nexus"},
		{name: "campus stays campus", input: "campus", want: "campus"},
		{name: "campuses becomes campus", input: "campuses", want: "campus"},
		{name: "bonus stays bonus", input: "bonus", want: "bonus"},
		{name: "viruses becomes virus", input: "viruses", want: "virus"},
		{name: "canvas stays canvas", input: "canvas", want: "canvas"},
		{name: "lens stays lens", input: "lens", want: "lens"},
		{name: "species stays species", input: "species", want: "species"},
		{name: "users becomes user", input: "users", want: "user"},
		{name: "accounts becomes account", input: "accounts", want: "account"},
		{name: "status stays status", input: "status", want: "status"},
		{name: "caches becomes cache", input: "caches", want: "cache"},
		{name: "niches becomes niche", input: "niches", want: "niche"},
		{name: "heroes becomes hero", input: "heroes", want: "hero"},
		{name: "hero stays hero", input: "hero", want: "hero"},
		{name: "children becomes child", input: "children", want: "child"},
		{name: "people becomes person", input: "people", want: "person"},
		{name: "women becomes woman", input: "women", want: "woman"},
		{name: "geese becomes goose", input: "geese", want: "goose"},
		{name: "specimen stays specimen", input: "specimen", want: "specimen"},
		{
			name:  "snake_case compound",
			input: "health_nexuses",
			want:  "health_nexus",
		},
		{
			name:  "snake_case statuses",
			input: "user_statuses",
			want:  "user_status",
		},
		{name: "pascal case users", input: "Users", want: "User"},
		{name: "empty string", input: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, inflection.Singular(tt.input))
		})
	}
}

func TestPlural(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "nexus becomes nexuses", input: "nexus", want: "nexuses"},
		{name: "user becomes users", input: "user", want: "users"},
		{name: "campus becomes campuses", input: "campus", want: "campuses"},
		{name: "virus becomes viruses", input: "virus", want: "viruses"},
		{name: "species stays species", input: "species", want: "species"},
		{name: "hero becomes heroes", input: "hero", want: "heroes"},
		{name: "heroes stays heroes", input: "heroes", want: "heroes"},
		{name: "potato becomes potatoes", input: "potato", want: "potatoes"},
		{name: "goose becomes geese", input: "goose", want: "geese"},
		{name: "children stays children", input: "children", want: "children"},
		{name: "people stays people", input: "people", want: "people"},
		{name: "men stays men", input: "men", want: "men"},
		{name: "women stays women", input: "women", want: "women"},
		{name: "mice stays mice", input: "mice", want: "mice"},
		{name: "geese stays geese", input: "geese", want: "geese"},
		{
			name:  "specimen becomes specimens",
			input: "specimen",
			want:  "specimens",
		},
		{name: "regimen becomes regimens", input: "regimen", want: "regimens"},
		{
			name:  "snake_case children",
			input: "team_children",
			want:  "team_children",
		},
		{
			name:  "snake_case nexus",
			input: "health_nexus",
			want:  "health_nexuses",
		},
		{name: "empty string", input: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, inflection.Plural(tt.input))
		})
	}
}
