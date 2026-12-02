-- +goose Up
CREATE TABLE spareparts (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name          TEXT NOT NULL,
  default_price INT4 NOT NULL CHECK (default_price >= 0),
  is_active     BOOLEAN NOT NULL DEFAULT TRUE,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX spareparts_name_key ON spareparts (lower(name));

-- +goose Down
DROP TABLE spareparts;
