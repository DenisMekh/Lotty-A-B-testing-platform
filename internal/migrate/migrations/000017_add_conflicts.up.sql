ALTER TABLE experiments
  ADD COLUMN IF NOT EXISTS conflict_domains TEXT[],
  ADD COLUMN IF NOT EXISTS conflict_policy VARCHAR(50) NOT NULL DEFAULT 'mutual_exclusion'
    CHECK (conflict_policy IN ('mutual_exclusion', 'priority', 'bid')),
  ADD COLUMN IF NOT EXISTS priority INTEGER NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS bid NUMERIC(10,4) DEFAULT 0;

CREATE TABLE IF NOT EXISTS conflict_audit (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  decision_id UUID NOT NULL,
  subject_id TEXT NOT NULL,
  domain TEXT NOT NULL,
  winner_experiment_id UUID NOT NULL,
  loser_experiment_ids TEXT[] NOT NULL,
  policy TEXT NOT NULL,
  reason TEXT NOT NULL,
  payload JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_conflict_audit_subject_id ON conflict_audit (subject_id);
CREATE INDEX IF NOT EXISTS idx_conflict_audit_domain ON conflict_audit (domain);
