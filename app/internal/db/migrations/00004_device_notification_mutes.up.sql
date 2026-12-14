-- a mute is for one device (push subscription) of the member instead of all of them;
-- rows from before 00004 are copied to every device the member had, a member without one
-- loses them (no push reached them anyway)
ALTER TABLE push_subscriptions
ADD CONSTRAINT push_subscriptions_endpoint_user_id_key UNIQUE (endpoint, user_id);
ALTER TABLE notification_mutes DROP CONSTRAINT notification_mutes_pkey,
ADD COLUMN endpoint TEXT;
INSERT INTO notification_mutes (household_id, user_id, kind, endpoint)
SELECT n.household_id, n.user_id, n.kind, p.endpoint
FROM notification_mutes n
JOIN push_subscriptions p ON p.user_id = n.user_id;
DELETE FROM notification_mutes WHERE endpoint IS NULL;
-- the device foreign key drops a device's mutes with it, and refuses to move a device to
-- another user while it still holds mutes (the subscribe upsert deletes them first)
ALTER TABLE notification_mutes ALTER COLUMN endpoint SET NOT NULL,
ADD PRIMARY KEY (endpoint, household_id, kind),
ADD CONSTRAINT notification_mutes_endpoint_user_id_fkey FOREIGN KEY (endpoint, user_id)
  REFERENCES push_subscriptions (endpoint, user_id) ON DELETE CASCADE;
