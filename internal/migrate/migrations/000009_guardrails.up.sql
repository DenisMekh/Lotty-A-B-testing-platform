CREATE TABLE metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) UNIQUE NOT NULL,
    display_name VARCHAR(500),
    description TEXT,
    aggregation_type VARCHAR(50) NOT NULL CHECK (aggregation_type IN ('count', 'rate', 'avg', 'p95')),
    event_type VARCHAR(255),
    property_key VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE guardrail_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    metric_key VARCHAR(255) NOT NULL,
    threshold DECIMAL(20,6) NOT NULL,
    window_minutes INTEGER NOT NULL CHECK (window_minutes > 0),
    action VARCHAR(50) NOT NULL CHECK (action IN ('pause', 'rollback')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_guardrail_rules_experiment ON guardrail_rules(experiment_id);

CREATE TABLE guardrail_triggers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    guardrail_rule_id UUID NOT NULL REFERENCES guardrail_rules(id),
    experiment_id UUID NOT NULL REFERENCES experiments(id),
    metric_key VARCHAR(255) NOT NULL,
    threshold DECIMAL(20,6) NOT NULL,
    actual_value DECIMAL(20,6) NOT NULL,
    window_minutes INTEGER NOT NULL,
    action_taken VARCHAR(50) NOT NULL,
    triggered_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_guardrail_triggers_experiment ON guardrail_triggers(experiment_id);

ALTER TABLE experiments ADD COLUMN IF NOT EXISTS guardrail_rollback BOOLEAN NOT NULL DEFAULT FALSE;

INSERT INTO metrics (name, display_name, aggregation_type, event_type, property_key) VALUES
    ('error_rate', 'Доля ошибок', 'rate', 'error', NULL),
    ('latency_avg', 'Средняя задержка (мс)', 'avg', 'latency', 'value'),
    ('latency_p95', '95-й перцентиль задержки (мс)', 'p95', 'latency', 'value')
ON CONFLICT (name) DO NOTHING;
