DROP TRIGGER notify_chore_log ON chore_log;
DELETE FROM chore_log WHERE kind = 'taken';
ALTER TABLE chore_log DROP CONSTRAINT chore_log_kind_check,
ADD CONSTRAINT chore_log_kind_check CHECK (kind IN ('done', 'skipped', 'passed'));
ALTER TABLE chore_log
DROP COLUMN prev_due,
DROP COLUMN prev_assignee_id,
DROP COLUMN prev_notified_on,
DROP COLUMN prev_nudged_on,
DROP COLUMN next_due,
DROP COLUMN next_assignee_id;
