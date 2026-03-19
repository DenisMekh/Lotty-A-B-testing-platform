package domain

import (
	"regexp"
	"strings"
)

const (
	OpAND = "AND"
	OpOR  = "OR"
	OpNOT = "NOT"

	OpEq         = "=="
	OpNe         = "!="
	OpIn         = "IN"
	OpNotIn      = "NOT_IN"
	OpGt         = ">"
	OpGte        = ">="
	OpLt         = "<"
	OpLte        = "<="
	OpContains   = "CONTAINS"
	OpNotContain = "NOT_CONTAINS"
	OpRegex      = "REGEX"
	OpNotRegex   = "NOT_REGEX"
)

type TargetingRule struct {
	Operator   string          `json:"operator"`
	Conditions []TargetingRule `json:"conditions,omitempty"`
	Attribute  string          `json:"attribute,omitempty"`
	Op         string          `json:"op,omitempty"`
	Value      interface{}     `json:"value,omitempty"`
}

func (r *TargetingRule) IsEmpty() bool {
	if r.Attribute != "" {
		return false
	}
	return r.Operator == "" && len(r.Conditions) == 0
}

func (r *TargetingRule) Evaluate(attributes map[string]interface{}) bool {
	if r.IsEmpty() {
		return true
	}
	switch r.Operator {
	case OpAND:
		for _, c := range r.Conditions {
			if !c.Evaluate(attributes) {
				return false
			}
		}
		return true
	case OpOR:
		for _, c := range r.Conditions {
			if c.Evaluate(attributes) {
				return true
			}
		}
		return false
	case OpNOT:
		if len(r.Conditions) == 0 {
			return true
		}
		return !r.Conditions[0].Evaluate(attributes)
	default:
		return evalCondition(r, attributes)
	}
}

func evalCondition(c *TargetingRule, attributes map[string]interface{}) bool {
	val, ok := attributes[c.Attribute]
	if !ok {
		return false
	}
	return compare(c.Op, val, c.Value)
}

func compare(op string, lhs, rhs interface{}) bool {
	switch op {
	case OpEq:
		return eq(lhs, rhs)
	case OpNe:
		return !eq(lhs, rhs)
	case OpIn:
		return in(rhs, lhs)
	case OpNotIn:
		return !in(rhs, lhs)
	case OpGt:
		return cmp(lhs, rhs) > 0
	case OpGte:
		return cmp(lhs, rhs) >= 0
	case OpLt:
		return cmp(lhs, rhs) < 0
	case OpLte:
		return cmp(lhs, rhs) <= 0
	case OpContains:
		return strContains(lhs, rhs)
	case OpNotContain:
		return !strContains(lhs, rhs)
	case OpRegex:
		return matchRegex(lhs, rhs)
	case OpNotRegex:
		return !matchRegex(lhs, rhs)
	default:
		return false
	}
}

func matchRegex(lhs, rhs interface{}) bool {
	s, ok1 := lhs.(string)
	pattern, ok2 := rhs.(string)
	if !ok1 || !ok2 {
		return false
	}
	matched, err := regexp.MatchString(pattern, s)
	if err != nil {
		return false
	}
	return matched
}

func eq(a, b interface{}) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	switch va := a.(type) {
	case string:
		if vb, ok := b.(string); ok {
			return va == vb
		}
	case float64:
		if vb, ok := toFloat(b); ok {
			return va == vb
		}
	case bool:
		if vb, ok := b.(bool); ok {
			return va == vb
		}
	}
	return false
}

func in(sliceOrVal, item interface{}) bool {
	switch v := sliceOrVal.(type) {
	case []interface{}:
		for _, elem := range v {
			if eq(item, elem) {
				return true
			}
		}
		return false
	case []string:
		if s, ok := item.(string); ok {
			for _, elem := range v {
				if elem == s {
					return true
				}
			}
		}
		return false
	default:
		return eq(sliceOrVal, item)
	}
}

func cmp(a, b interface{}) int {
	fa, oka := toFloat(a)
	fb, okb := toFloat(b)
	if !oka || !okb {
		sa, oka := a.(string)
		sb, okb := b.(string)
		if oka && okb {
			if sa < sb {
				return -1
			}
			if sa > sb {
				return 1
			}
			return 0
		}
		return 0
	}
	if fa < fb {
		return -1
	}
	if fa > fb {
		return 1
	}
	return 0
}

func strContains(lhs, rhs interface{}) bool {
	s, ok1 := lhs.(string)
	sub, ok2 := rhs.(string)
	if !ok1 || !ok2 {
		return false
	}
	return strings.Contains(s, sub)
}

func toFloat(v interface{}) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	default:
		return 0, false
	}
}
