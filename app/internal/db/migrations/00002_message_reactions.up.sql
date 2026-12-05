-- an emoji a member put under a chat message, one row per member and emoji
CREATE TABLE message_reactions (
  message_id UUID NOT NULL,
  household_id UUID NOT NULL,
  user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  emoji TEXT NOT NULL CHECK (length(emoji) <= 64),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (message_id, user_id, emoji),
  FOREIGN KEY (message_id, household_id) REFERENCES messages (id, household_id) ON DELETE CASCADE
);
CREATE TRIGGER notify_message_reactions AFTER INSERT OR UPDATE OR DELETE ON message_reactions
FOR EACH ROW EXECUTE FUNCTION notify_household('chat');
