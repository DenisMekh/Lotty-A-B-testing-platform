package domain

import (
	"fmt"
	"time"
)

type ValueType string

const (
	ValueTypeString  ValueType = "string"
	ValueTypeNumber  ValueType = "number"
	ValueTypeInteger ValueType = "integer"
	ValueTypeFloat   ValueType = "float"
	ValueTypeBoolean ValueType = "boolean"
)

var validValueTypes = map[ValueType]struct{}{
	ValueTypeString:  {},
	ValueTypeNumber:  {},
	ValueTypeInteger: {},
	ValueTypeFloat:   {},
	ValueTypeBoolean: {},
}

func ValidValueType(vt ValueType) bool {
	_, ok := validValueTypes[vt]
	return ok
}

type FeatureFlag struct {
	ID           string      `json:"id"`
	Key          string      `json:"key"`
	ValueType    ValueType   `json:"value_type"`
	DefaultValue interface{} `json:"default_value"`
	Description  string      `json:"description"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

func (f *FeatureFlag) Validate() error {
	if f.Key == "" {
		return fmt.Errorf("ключ обязателен")
	}

	if _, ok := validValueTypes[f.ValueType]; !ok {
		return fmt.Errorf("неверный тип значения: %s", f.ValueType)
	}

	if f.DefaultValue == nil {
		return fmt.Errorf("значение по умолчанию обязательно")
	}

	if err := ValidateValueType(f.ValueType, f.DefaultValue); err != nil {
		return err
	}

	return nil
}

func ValidateValueType(vt ValueType, val interface{}) error {
	switch vt {
	case ValueTypeString:
		if _, ok := val.(string); !ok {
			return fmt.Errorf("значение по умолчанию должно быть строкой")
		}
	case ValueTypeNumber, ValueTypeFloat:
		if _, ok := val.(float64); !ok {
			return fmt.Errorf("значение по умолчанию должно быть числом")
		}
	case ValueTypeInteger:
		switch f := val.(type) {
		case float64:
			if f != float64(int64(f)) {
				return fmt.Errorf("значение по умолчанию должно быть целым числом, получено дробное")
			}
		default:
			return fmt.Errorf("значение по умолчанию должно быть целым числом")
		}
	case ValueTypeBoolean:
		if _, ok := val.(bool); !ok {
			return fmt.Errorf("значение по умолчанию должно быть булевым")
		}
	}
	return nil
}
