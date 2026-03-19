ALTER TABLE experiments DROP COLUMN IF EXISTS guardrail_rollback;
DROP TABLE IF EXISTS guardrail_triggers;
DROP TABLE IF EXISTS guardrail_rules;
DROP TABLE IF EXISTS metrics;
