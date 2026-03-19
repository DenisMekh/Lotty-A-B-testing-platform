CREATE TABLE decisions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subject_id VARCHAR(500) NOT NULL,
    flag_key VARCHAR(255) NOT NULL,
    experiment_id UUID REFERENCES experiments(id),
    variant_id UUID REFERENCES experiment_variants(id),
    config_version INTEGER NOT NULL DEFAULT 0,
    reason VARCHAR(50) NOT NULL DEFAULT 'default',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_decisions_subject_flag ON decisions(subject_id, flag_key);
CREATE INDEX idx_decisions_subject ON decisions(subject_id);
CREATE INDEX idx_decisions_experiment ON decisions(experiment_id);
CREATE INDEX idx_decisions_created_at ON decisions(created_at);
