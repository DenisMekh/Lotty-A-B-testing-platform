package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFeatureFlag_Validate(t *testing.T) {
	tests := []struct {
		name    string
		flag    FeatureFlag
		wantErr string
	}{
		{"valid string", FeatureFlag{Key: "f1", ValueType: ValueTypeString, DefaultValue: "hello"}, ""},
		{"valid number", FeatureFlag{Key: "f2", ValueType: ValueTypeNumber, DefaultValue: float64(42)}, ""},
		{"valid boolean", FeatureFlag{Key: "f3", ValueType: ValueTypeBoolean, DefaultValue: true}, ""},
		{"valid integer", FeatureFlag{Key: "f4", ValueType: ValueTypeInteger, DefaultValue: float64(10)}, ""},
		{"valid float", FeatureFlag{Key: "f5", ValueType: ValueTypeFloat, DefaultValue: float64(3.14)}, ""},
		{"missing key", FeatureFlag{ValueType: ValueTypeString, DefaultValue: "x"}, "ключ"},
		{"invalid value_type", FeatureFlag{Key: "f", ValueType: "list", DefaultValue: "x"}, "неверный тип"},
		{"nil default_value", FeatureFlag{Key: "f", ValueType: ValueTypeString}, "значение по умолчанию"},
		{"wrong default type string→number", FeatureFlag{Key: "f", ValueType: ValueTypeString, DefaultValue: float64(1)}, "строкой"},
		{"wrong default type number→string", FeatureFlag{Key: "f", ValueType: ValueTypeNumber, DefaultValue: "x"}, "числом"},
		{"wrong default type boolean→string", FeatureFlag{Key: "f", ValueType: ValueTypeBoolean, DefaultValue: "x"}, "булевым"},
		{"integer rejects float value", FeatureFlag{Key: "f", ValueType: ValueTypeInteger, DefaultValue: float64(3.14)}, "целым"},
		{"integer rejects string", FeatureFlag{Key: "f", ValueType: ValueTypeInteger, DefaultValue: "x"}, "целым"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.flag.Validate()
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			}
		})
	}
}

func TestValidateValueType(t *testing.T) {
	assert.NoError(t, ValidateValueType(ValueTypeString, "hello"))
	assert.NoError(t, ValidateValueType(ValueTypeNumber, float64(42)))
	assert.NoError(t, ValidateValueType(ValueTypeBoolean, true))
	assert.NoError(t, ValidateValueType(ValueTypeInteger, float64(5)))
	assert.NoError(t, ValidateValueType(ValueTypeFloat, float64(3.14)))

	assert.Error(t, ValidateValueType(ValueTypeString, 42))
	assert.Error(t, ValidateValueType(ValueTypeNumber, "x"))
	assert.Error(t, ValidateValueType(ValueTypeBoolean, "x"))
	assert.Error(t, ValidateValueType(ValueTypeInteger, float64(3.14)))
	assert.Error(t, ValidateValueType(ValueTypeInteger, "x"))
}

func TestValidateValueType_AllTypes(t *testing.T) {
	tests := []struct {
		vt   ValueType
		val  interface{}
		want bool
	}{
		{ValueTypeString, "hello", true},
		{ValueTypeNumber, float64(42), true},
		{ValueTypeInteger, float64(10), true},
		{ValueTypeFloat, float64(3.14), true},
		{ValueTypeBoolean, true, true},
		{ValueTypeString, 42, false},
		{ValueTypeInteger, float64(3.14), false},
		{ValueTypeInteger, "x", false},
	}
	for _, tt := range tests {
		err := ValidateValueType(tt.vt, tt.val)
		if tt.want {
			assert.NoError(t, err, "ValidateValueType(%s, %v)", tt.vt, tt.val)
		} else {
			assert.Error(t, err, "ValidateValueType(%s, %v)", tt.vt, tt.val)
		}
	}
}

func TestValidateValueType_Integer_FloatValue(t *testing.T) {
	err := ValidateValueType(ValueTypeInteger, float64(3.14))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "целым")
}

func TestValidateValueType_Unknown(t *testing.T) {
	f := FeatureFlag{Key: "f", ValueType: "unknown", DefaultValue: "v"}
	err := f.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "неверный тип")
}
