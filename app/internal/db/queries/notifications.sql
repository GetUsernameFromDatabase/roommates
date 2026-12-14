-- the kinds the member turned off in the household on one device, see notification_mutes
-- name: ListNotificationMutes :many
SELECT kind
FROM notification_mutes
WHERE endpoint = $1
  AND household_id = $2
  AND user_id = $3;
-- name: MuteNotification :exec
INSERT INTO notification_mutes (endpoint, household_id, user_id, kind)
VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING;
-- name: UnmuteNotification :exec
DELETE FROM notification_mutes
WHERE endpoint = $1
  AND household_id = $2
  AND user_id = $3
  AND kind = $4;
-- whether the endpoint is a device of the user
-- name: IsPushDeviceOfUser :one
SELECT EXISTS (
    SELECT 1
    FROM push_subscriptions
    WHERE endpoint = $1
      AND user_id = $2
  );
-- a device moving to another user leaves the previous user's mutes behind
-- name: DeleteNotificationMutesOfOtherUsers :exec
DELETE FROM notification_mutes
WHERE endpoint = $1
  AND user_id <> $2;
-- a renewed subscription keeps the mutes of the one it replaces
-- name: MoveNotificationMutes :exec
UPDATE notification_mutes
SET endpoint = sqlc.arg(new_endpoint)
WHERE notification_mutes.endpoint = sqlc.arg(old_endpoint)
  AND notification_mutes.user_id = sqlc.arg(user_id)
  AND NOT EXISTS (
    SELECT 1
    FROM notification_mutes m
    WHERE m.endpoint = sqlc.arg(new_endpoint)
      AND m.household_id = notification_mutes.household_id
      AND m.kind = notification_mutes.kind
  );
