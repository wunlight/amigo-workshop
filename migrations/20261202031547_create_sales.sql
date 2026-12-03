-- +goose Up
CREATE TABLE sales (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  idempotency_key UUID NOT NULL UNIQUE,
  payment_method TEXT NOT NULL CHECK (payment_method IN ('CASH', 'TRANSFER', 'QRIS')),
  total_amount    INT4 NOT NULL CHECK (total_amount >= 0),
  notes           TEXT,
  sold_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  voided_at       TIMESTAMPTZ,
  voided_by       UUID REFERENCES users(id),
  void_reason     TEXT,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by      UUID NOT NULL REFERENCES users(id)
);
CREATE INDEX sales_sold_at_idx ON sales (sold_at DESC);

-- +goose Down
DROP TABLE sales;
