-- +goose Up
CREATE TABLE logs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  type TEXT NOT NULL,
  method TEXT NOT NULL,
  url TEXT NOT NULL,
  ip_address TEXT,
  user_agent TEXT,
  body JSONB,
  created_by UUID,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE logs;
