ALTER TABLE outbox_jobs ADD COLUMN delivery_key TEXT;
CREATE UNIQUE INDEX idx_outbox_delivery_key ON outbox_jobs(delivery_key) WHERE delivery_key IS NOT NULL;
