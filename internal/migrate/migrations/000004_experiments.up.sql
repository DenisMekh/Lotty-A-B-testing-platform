CREATE TABLE experiments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(500) NOT NULL,
    flag_key VARCHAR(255) NOT NULL REFERENCES feature_flags(key),
    status VARCHAR(50) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft','in_review','approved','running','paused','completed','archived','rejected')),
    owner_id UUID NOT NULL REFERENCES users(id),
    audience_percentage DECIMAL(5,2) NOT NULL CHECK (audience_percentage > 0 AND audience_percentage <= 100),
    targeting_rules JSONB,
    config_version INTEGER NOT NULL DEFAULT 1,
    description TEXT,
    hypothesis TEXT,
    conclusion_type VARCHAR(50) CHECK (conclusion_type IN ('rollout_winner','rollback','no_effect')),
    conclusion_comment TEXT,
    winner_variant_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);

CREATE TABLE experiment_variants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    value JSONB NOT NULL,
    weight DECIMAL(5,2) NOT NULL CHECK (weight > 0),
    is_control BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE experiment_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL REFERENCES experiments(id),
    version INTEGER NOT NULL,
    config_snapshot JSONB NOT NULL,
    changed_by UUID REFERENCES users(id),
    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE approver_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experimenter_id UUID NOT NULL REFERENCES users(id),
    min_approvals INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE approver_group_members (
    group_id UUID REFERENCES approver_groups(id) ON DELETE CASCADE,
    approver_id UUID REFERENCES users(id),
    PRIMARY KEY (group_id, approver_id)
);

CREATE INDEX idx_experiments_flag_key ON experiments(flag_key);
CREATE INDEX idx_experiments_status ON experiments(status);
CREATE INDEX idx_experiment_variants_experiment ON experiment_variants(experiment_id);
