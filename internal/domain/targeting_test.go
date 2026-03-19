package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTargetingRule_Evaluate(t *testing.T) {
	leaf := func(attr, op string, val interface{}) TargetingRule {
		return TargetingRule{Operator: op, Attribute: attr, Op: op, Value: val}
	}
	tests := []struct {
		name       string
		rule       TargetingRule
		attributes map[string]interface{}
		want       bool
	}{
		{
			name:       "empty rule passes",
			rule:       TargetingRule{},
			attributes: map[string]interface{}{"x": 1},
			want:       true,
		},
		{
			name:       "simple eq match",
			rule:       leaf("country", OpEq, "US"),
			attributes: map[string]interface{}{"country": "US"},
			want:       true,
		},
		{
			name:       "simple eq no match",
			rule:       leaf("country", OpEq, "US"),
			attributes: map[string]interface{}{"country": "RU"},
			want:       false,
		},
		{
			name:       "eq missing attribute",
			rule:       leaf("country", OpEq, "US"),
			attributes: map[string]interface{}{},
			want:       false,
		},
		{
			name: "AND both true",
			rule: TargetingRule{
				Operator: OpAND,
				Conditions: []TargetingRule{
					leaf("a", OpEq, float64(1)),
					leaf("b", OpEq, "x"),
				},
			},
			attributes: map[string]interface{}{"a": float64(1), "b": "x"},
			want:       true,
		},
		{
			name: "AND one false",
			rule: TargetingRule{
				Operator: OpAND,
				Conditions: []TargetingRule{
					leaf("a", OpEq, float64(1)),
					leaf("b", OpEq, "x"),
				},
			},
			attributes: map[string]interface{}{"a": float64(1), "b": "y"},
			want:       false,
		},
		{
			name: "OR one true",
			rule: TargetingRule{
				Operator: OpOR,
				Conditions: []TargetingRule{
					leaf("a", OpEq, float64(1)),
					leaf("b", OpEq, "x"),
				},
			},
			attributes: map[string]interface{}{"a": float64(2), "b": "x"},
			want:       true,
		},
		{
			name: "OR both false",
			rule: TargetingRule{
				Operator: OpOR,
				Conditions: []TargetingRule{
					leaf("a", OpEq, float64(1)),
					leaf("b", OpEq, "x"),
				},
			},
			attributes: map[string]interface{}{"a": float64(2), "b": "y"},
			want:       false,
		},
		{
			name: "NOT true becomes false",
			rule: TargetingRule{
				Operator:   OpNOT,
				Conditions: []TargetingRule{leaf("a", OpEq, float64(1))},
			},
			attributes: map[string]interface{}{"a": float64(1)},
			want:       false,
		},
		{
			name: "NOT false becomes true",
			rule: TargetingRule{
				Operator:   OpNOT,
				Conditions: []TargetingRule{leaf("a", OpEq, float64(1))},
			},
			attributes: map[string]interface{}{"a": float64(2)},
			want:       true,
		},
		{
			name:       "IN match",
			rule:       leaf("role", OpIn, []interface{}{"admin", "user"}),
			attributes: map[string]interface{}{"role": "admin"},
			want:       true,
		},
		{
			name:       "comparison gt",
			rule:       leaf("score", OpGt, float64(10)),
			attributes: map[string]interface{}{"score": float64(15)},
			want:       true,
		},
		{
			name:       "REGEX match",
			rule:       leaf("slug", OpRegex, "^hello-.*"),
			attributes: map[string]interface{}{"slug": "hello-world"},
			want:       true,
		},
		{
			name:       "REGEX no match",
			rule:       leaf("slug", OpRegex, "^bar"),
			attributes: map[string]interface{}{"slug": "foo"},
			want:       false,
		},
		{
			name:       "NOT_REGEX match",
			rule:       leaf("slug", OpNotRegex, "^bar"),
			attributes: map[string]interface{}{"slug": "foo"},
			want:       true,
		},
		{
			name:       "REGEX invalid pattern",
			rule:       leaf("x", OpRegex, "[invalid"),
			attributes: map[string]interface{}{"x": "test"},
			want:       false,
		},
		// NEQ
		{
			name:       "NEQ match",
			rule:       leaf("country", OpNe, "RU"),
			attributes: map[string]interface{}{"country": "US"},
			want:       true,
		},
		{
			name:       "NEQ no match",
			rule:       leaf("country", OpNe, "RU"),
			attributes: map[string]interface{}{"country": "RU"},
			want:       false,
		},
		// NOT_IN
		{
			name:       "NOT_IN match",
			rule:       leaf("country", OpNotIn, []interface{}{"RU", "BY"}),
			attributes: map[string]interface{}{"country": "US"},
			want:       true,
		},
		{
			name:       "NOT_IN no match",
			rule:       leaf("country", OpNotIn, []interface{}{"RU", "BY"}),
			attributes: map[string]interface{}{"country": "RU"},
			want:       false,
		},
		// GTE
		{
			name:       "GTE equal",
			rule:       leaf("age", OpGte, float64(18)),
			attributes: map[string]interface{}{"age": float64(18)},
			want:       true,
		},
		{
			name:       "GTE greater",
			rule:       leaf("age", OpGte, float64(18)),
			attributes: map[string]interface{}{"age": float64(25)},
			want:       true,
		},
		{
			name:       "GTE less",
			rule:       leaf("age", OpGte, float64(18)),
			attributes: map[string]interface{}{"age": float64(16)},
			want:       false,
		},
		// LT
		{
			name:       "LT match",
			rule:       leaf("age", OpLt, float64(18)),
			attributes: map[string]interface{}{"age": float64(16)},
			want:       true,
		},
		{
			name:       "LT no match",
			rule:       leaf("age", OpLt, float64(18)),
			attributes: map[string]interface{}{"age": float64(18)},
			want:       false,
		},
		// LTE
		{
			name:       "LTE equal",
			rule:       leaf("age", OpLte, float64(18)),
			attributes: map[string]interface{}{"age": float64(18)},
			want:       true,
		},
		{
			name:       "LTE less",
			rule:       leaf("age", OpLte, float64(18)),
			attributes: map[string]interface{}{"age": float64(10)},
			want:       true,
		},
		{
			name:       "LTE greater",
			rule:       leaf("age", OpLte, float64(18)),
			attributes: map[string]interface{}{"age": float64(25)},
			want:       false,
		},
		// CONTAINS
		{
			name:       "CONTAINS match",
			rule:       leaf("email", OpContains, "@gmail.com"),
			attributes: map[string]interface{}{"email": "user@gmail.com"},
			want:       true,
		},
		{
			name:       "CONTAINS no match",
			rule:       leaf("email", OpContains, "@gmail.com"),
			attributes: map[string]interface{}{"email": "user@yahoo.com"},
			want:       false,
		},
		// NOT_CONTAINS
		{
			name:       "NOT_CONTAINS match",
			rule:       leaf("email", OpNotContain, "@spam.com"),
			attributes: map[string]interface{}{"email": "user@gmail.com"},
			want:       true,
		},
		{
			name:       "NOT_CONTAINS no match",
			rule:       leaf("email", OpNotContain, "@gmail.com"),
			attributes: map[string]interface{}{"email": "user@gmail.com"},
			want:       false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.rule.Evaluate(tt.attributes)
			assert.Equal(t, tt.want, got)
		})
	}
}
