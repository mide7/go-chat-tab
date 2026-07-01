-- Custom SQL migration file, put your code below! --
-- NOTE: Function to sync the last message of a group when a message is created or deleted --
DROP FUNCTION IF EXISTS handle_group_last_message_sync;
CREATE OR REPLACE FUNCTION handle_group_last_message_sync() RETURNS TRIGGER AS $$ BEGIN -- CASE 1: A new message is sent
    IF (TG_OP = 'INSERT') THEN
UPDATE groups
SET last_message_id = NEW.id,
    last_message_time = NEW.created_at,
    last_message_sequence = NEW.sequence,
    updated_at = NOW()
WHERE id = NEW.group_id;
RETURN NEW;
-- CASE 2: Message updated (Handle Soft Delete)
ELSIF (TG_OP = 'UPDATE') THEN -- Check if message was JUST soft-deleted
IF (
    OLD.deleted_at IS NULL
    AND NEW.deleted_at IS NOT NULL
) THEN -- Only update group if the deleted message was the last_message_id
UPDATE groups
SET (
        last_message_id,
        last_message_time,
        last_message_sequence
    ) = (
        SELECT id,
            created_at,
            sequence
        FROM messages
        WHERE group_id = NEW.group_id
            AND deleted_at IS NULL
        ORDER BY sequence DESC,
            created_at DESC
        LIMIT 1
    ), updated_at = NOW()
WHERE id = NEW.group_id
    AND last_message_id = NEW.id;
END IF;
RETURN NEW;
-- CASE 3: The current "last message" is deleted
ELSIF (TG_OP = 'DELETE') THEN -- Only run the expensive "find previous" query if the deleted message was actually the last one
UPDATE groups
SET (
        last_message_id,
        last_message_time,
        last_message_sequence
    ) = (
        SELECT id,
            created_at,
            sequence
        FROM messages
        WHERE group_id = OLD.group_id
            AND deleted_at IS NULL
        ORDER BY sequence DESC,
            created_at DESC
        LIMIT 1
    ), updated_at = NOW()
WHERE id = OLD.group_id
    AND last_message_id = OLD.id;
RETURN OLD;
END IF;
END;
$$ LANGUAGE plpgsql;
--> statement-breakpoint
DROP TRIGGER IF EXISTS trigger_sync_last_message ON messages;
CREATE TRIGGER trigger_sync_last_message
AFTER
INSERT
    OR DELETE
    OR
UPDATE OF deleted_at ON messages FOR EACH ROW EXECUTE FUNCTION handle_group_last_message_sync();
--> statement-breakpoint