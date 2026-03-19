CREATE TABLE IF NOT EXISTS learnings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL REFERENCES experiments(id),
    experiment_name TEXT NOT NULL DEFAULT '',
    flag_key TEXT NOT NULL DEFAULT '',
    hypothesis TEXT NOT NULL,
    primary_metric TEXT NOT NULL,
    guardrails_used TEXT[] NOT NULL DEFAULT '{}',
    result TEXT NOT NULL CHECK (result IN ('rollout','rollback','no_effect')),
    result_comment TEXT NOT NULL,
    winner_variant TEXT NOT NULL DEFAULT '',
    targeting_summary TEXT NOT NULL DEFAULT '',
    tags TEXT[] NOT NULL DEFAULT '{}',
    notes TEXT NOT NULL,
    report_link TEXT NOT NULL DEFAULT '',
    ticket_link TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_learnings_experiment_id ON learnings(experiment_id);
CREATE INDEX idx_learnings_flag_key ON learnings(flag_key);
CREATE INDEX idx_learnings_result ON learnings(result);
CREATE INDEX idx_learnings_tags ON learnings USING GIN(tags);
CREATE INDEX idx_learnings_created_at ON learnings(created_at);


ALTER TABLE learnings ADD COLUMN fts tsvector
    GENERATED ALWAYS AS (
        to_tsvector('russian', coalesce(hypothesis,'') || ' ' || coalesce(notes,'') || ' ' || coalesce(result_comment,'') || ' ' || coalesce(experiment_name,''))
    ) STORED;
CREATE INDEX idx_learnings_fts ON learnings USING GIN(fts);
