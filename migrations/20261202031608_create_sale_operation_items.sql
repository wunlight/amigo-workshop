-- +goose Up
CREATE TABLE sale_operation_items (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  sale_id      UUID NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
  operation_id UUID REFERENCES operations(id) ON DELETE SET NULL,
  name         TEXT NOT NULL,
  qty          INT NOT NULL DEFAULT 1 CHECK (qty > 0),
  unit_price   INT4 NOT NULL CHECK (unit_price >= 0),
  subtotal     INT4 GENERATED ALWAYS AS (qty * unit_price) STORED
);
CREATE INDEX sale_operation_items_sale_id_idx ON sale_operation_items (sale_id);

-- +goose Down
DROP TABLE sale_operation_items;
