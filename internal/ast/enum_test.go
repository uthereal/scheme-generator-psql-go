package ast_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

func TestEnum_ToGoPascalName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		enum ast.Enum
		want string
	}{
		{
			name: "snake case enum without schema",
			enum: ast.Enum{
				Name:   "order_status",
				Values: []string{"PENDING", "COMPLETED"},
			},
			want: "OrderStatus",
		},
		{
			name: "single word enum without schema",
			enum: ast.Enum{
				Name:   "status",
				Values: []string{"ACTIVE", "INACTIVE"},
			},
			want: "Status",
		},
		{
			name: "empty schema name returns enum name only",
			enum: ast.Enum{
				Name:   "status",
				Schema: &ast.Schema{Name: ""},
				Values: []string{"ACTIVE"},
			},
			want: "Status",
		},
		{
			name: "schema prefixed public enum",
			enum: ast.Enum{
				Name:   "user_status",
				Schema: &ast.Schema{Name: "public"},
				Values: []string{"active", "inactive"},
			},
			want: "PublicUserStatus",
		},
		{
			name: "schema prefixed custom schema enum",
			enum: ast.Enum{
				Name:   "franchise_inquiry_status",
				Schema: &ast.Schema{Name: "nexus"},
				Values: []string{"pending", "contacted"},
			},
			want: "NexusFranchiseInquiryStatus",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.enum.ToGoPascalName())
		})
	}
}

func TestEnum_ValueToGoPascalName(t *testing.T) {
	t.Parallel()

	e := ast.Enum{}

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "uppercase active", value: "ACTIVE", want: "Active"},
		{name: "snake case", value: "IN_PROGRESS", want: "InProgress"},
		{name: "empty value falls back to Empty", value: "", want: "Empty"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, e.ValueToGoPascalName(tt.value))
		})
	}
}

func TestEnum_FormatConst(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		enum ast.Enum
		val  string
		want string
	}{
		{
			name: "short single line const",
			enum: ast.Enum{Name: "status", Schema: &ast.Schema{Name: "public"}},
			val:  "active",
			want: `const PublicStatusActive PublicStatus = "active"`,
		},
		{
			name: "empty string label uses Empty suffix",
			enum: ast.Enum{Name: "status", Schema: &ast.Schema{Name: "public"}},
			val:  "",
			want: `const PublicStatusEmpty PublicStatus = ""`,
		},
		{
			name: "wrapped conversion when single line exceeds 80 cols",
			enum: ast.Enum{
				Name:   "franchise_inquiry_status",
				Schema: &ast.Schema{Name: "nexus"},
			},
			val:  "contacted",
			want: "const NexusFranchiseInquiryStatusContacted = NexusFranchiseInquiryStatus(\n\t\"contacted\",\n)",
		},
		{
			name: "wrapped after equals when conversion header exceeds 80 cols",
			enum: ast.Enum{
				Name:   "franchise_inquiry_status",
				Schema: &ast.Schema{Name: "nexus"},
			},
			val:  "pending_verification",
			want: "const NexusFranchiseInquiryStatusPendingVerification =\n\tNexusFranchiseInquiryStatus(\"pending_verification\")",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.enum.FormatConst(tt.val))
		})
	}
}

func TestEnum_FormatConsts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		enum ast.Enum
		want []string
	}{
		{
			name: "deduplicates values mapping to same pascal name",
			enum: ast.Enum{
				Name:   "status",
				Schema: &ast.Schema{Name: "public"},
				Values: []string{"in-progress", "in_progress", "active"},
			},
			want: []string{
				`const PublicStatusInProgress PublicStatus = "in-progress"`,
				`const PublicStatusInProgress2 PublicStatus = "in_progress"`,
				`const PublicStatusActive PublicStatus = "active"`,
			},
		},
		{
			name: "avoids suffix collision with explicit numbered value",
			enum: ast.Enum{
				Name:   "status",
				Schema: &ast.Schema{Name: "public"},
				Values: []string{"in_progress_2", "in-progress", "in_progress"},
			},
			want: []string{
				`const PublicStatusInProgress2 PublicStatus = "in_progress_2"`,
				`const PublicStatusInProgress PublicStatus = "in-progress"`,
				`const PublicStatusInProgress3 PublicStatus = "in_progress"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.enum.FormatConsts())
		})
	}
}
