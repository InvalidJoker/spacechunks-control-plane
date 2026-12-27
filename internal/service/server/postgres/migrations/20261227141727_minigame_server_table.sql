-- migrate:up
ALTER TABLE server RENAME TO minigame_server;
ALTER TABLE minigame_server ALTER COLUMN image_id SET NOT NULL;
ALTER TABLE minigame_server DROP COLUMN type;
DROP TYPE server_type;

-- migrate:down
