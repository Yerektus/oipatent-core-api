CREATE TYPE ip_object_status_enum AS ENUM (
    'draft',
    'filed',
    'examination',
    'granted',
    'rejected',
    'withdrawn'
);

ALTER TABLE ip_objects
    ADD COLUMN status ip_object_status_enum NOT NULL DEFAULT 'draft';

CREATE INDEX ip_objects_status_idx ON ip_objects (status);

CREATE TABLE ip_object_status_history (
    id UUID PRIMARY KEY,
    ip_object_id UUID NOT NULL REFERENCES ip_objects(id) ON DELETE CASCADE,

    from_status ip_object_status_enum,
    to_status ip_object_status_enum NOT NULL,

    changed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    comment TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ip_object_status_history_object_idx ON ip_object_status_history (ip_object_id, created_at);

INSERT INTO ip_object_status_history (id, ip_object_id, from_status, to_status, changed_by, created_at)
SELECT gen_random_uuid(), id, NULL, 'draft', user_id, created_at
FROM ip_objects;
