DROP INDEX IF EXISTS idx_conflict_audit_domain;
DROP INDEX IF EXISTS idx_conflict_audit_subject_id;
DROP TABLE IF EXISTS conflict_audit;

ALTER TABLE experiments
  DROP COLUMN IF EXISTS conflict_domains,
  DROP COLUMN IF EXISTS conflict_policy,
  DROP COLUMN IF EXISTS priority,
  DROP COLUMN IF EXISTS bid;
