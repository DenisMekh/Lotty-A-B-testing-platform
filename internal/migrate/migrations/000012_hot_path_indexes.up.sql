-- Составной индекс для идемпотентности decide: subject + flag + config_version
CREATE INDEX IF NOT EXISTS idx_decisions_subject_flag_ver
    ON decisions(subject_id, flag_key, config_version);

-- Составной индекс для JOIN-ов в отчётах: decisions → experiment + variant
CREATE INDEX IF NOT EXISTS idx_decisions_experiment_variant
    ON decisions(experiment_id, variant_id)
    WHERE experiment_id IS NOT NULL;

-- Составной индекс для фильтрации событий в отчётах и guardrail-проверках
CREATE INDEX IF NOT EXISTS idx_events_type_attr_ts
    ON events(event_type, attribution_status, event_timestamp)
    WHERE attribution_status = 'attributed';

-- Индекс для отчётной агрегации: attributed + timestamp range
CREATE INDEX IF NOT EXISTS idx_events_attr_ts
    ON events(attribution_status, event_timestamp)
    WHERE attribution_status = 'attributed';
