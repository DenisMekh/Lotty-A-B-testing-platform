CREATE TABLE event_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) UNIQUE NOT NULL,
    display_name VARCHAR(500),
    description TEXT,
    required_fields JSONB NOT NULL DEFAULT '[]',
    field_validations JSONB NOT NULL DEFAULT '{}',
    requires_exposure BOOLEAN NOT NULL DEFAULT FALSE,
    is_exposure BOOLEAN NOT NULL DEFAULT FALSE,
    archived BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE events (
    id UUID PRIMARY KEY,
    event_type VARCHAR(255) NOT NULL,
    decision_id UUID NOT NULL REFERENCES decisions(id),
    subject_id VARCHAR(500) NOT NULL,
    properties JSONB NOT NULL DEFAULT '{}',
    event_timestamp TIMESTAMPTZ NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    attribution_status VARCHAR(50) NOT NULL DEFAULT 'pending'
        CHECK (attribution_status IN ('pending', 'attributed', 'rejected')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON COLUMN events.id IS 'event_id от клиента, дедупликация по этому полю';
CREATE INDEX idx_events_decision ON events(decision_id);
CREATE INDEX idx_events_type ON events(event_type);
CREATE INDEX idx_events_subject ON events(subject_id);
CREATE INDEX idx_events_timestamp ON events(event_timestamp);
CREATE INDEX idx_events_attribution ON events(decision_id, attribution_status) WHERE attribution_status IN ('pending', 'attributed');
CREATE INDEX idx_event_types_name ON event_types(name) WHERE NOT archived;
