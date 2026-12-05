-- the chore's turn before and after the entry, for undo; NULL on rows from before 00003
ALTER TABLE chore_log
ADD COLUMN prev_due DATE,
ADD COLUMN prev_assignee_id UUID REFERENCES users (id),
ADD COLUMN prev_notified_on DATE,
ADD COLUMN prev_nudged_on DATE,
ADD COLUMN next_due DATE,
ADD COLUMN next_assignee_id UUID REFERENCES users (id);
ALTER TABLE chore_log DROP CONSTRAINT chore_log_kind_check,
ADD CONSTRAINT chore_log_kind_check CHECK (kind IN ('done', 'skipped', 'passed', 'taken'));
-- replaces the Go-side notify of a log row that left the chores row unchanged
CREATE TRIGGER notify_chore_log AFTER INSERT OR UPDATE OR DELETE ON chore_log
FOR EACH ROW EXECUTE FUNCTION notify_household('chores');
