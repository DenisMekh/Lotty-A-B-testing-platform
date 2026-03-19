ALTER TABLE feature_flags DROP CONSTRAINT IF EXISTS feature_flags_value_type_check;
ALTER TABLE feature_flags ADD CONSTRAINT feature_flags_value_type_check
    CHECK (value_type IN ('string', 'number', 'integer', 'float', 'boolean'));
