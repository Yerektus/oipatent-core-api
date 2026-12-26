DROP TABLE IF EXISTS ip_object_status_history;

DROP INDEX IF EXISTS ip_objects_status_idx;

ALTER TABLE ip_objects DROP COLUMN IF EXISTS status;

DROP TYPE IF EXISTS ip_object_status_enum;
