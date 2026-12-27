-- migrate:up
ALTER TABLE server ADD COLUMN image_id UUID REFERENCES image(id);

-- migrate:down
