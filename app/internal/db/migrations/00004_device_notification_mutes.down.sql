ALTER TABLE notification_mutes DROP CONSTRAINT notification_mutes_endpoint_user_id_fkey,
DROP CONSTRAINT notification_mutes_pkey;
-- one row per member again: a kind muted on any of their devices stays muted
DELETE FROM notification_mutes a USING notification_mutes b
WHERE a.household_id = b.household_id
  AND a.user_id = b.user_id
  AND a.kind = b.kind
  AND a.endpoint > b.endpoint;
ALTER TABLE notification_mutes DROP COLUMN endpoint,
ADD PRIMARY KEY (household_id, user_id, kind);
ALTER TABLE push_subscriptions DROP CONSTRAINT push_subscriptions_endpoint_user_id_key;
