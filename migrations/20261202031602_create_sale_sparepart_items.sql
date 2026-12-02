-- +goose Up
CREATE TABLE sale_sparepart_items (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  sale_id      UUID NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
  sparepart_id UUID REFERENCES spareparts(id) ON DELETE SET NULL,
  name         TEXT NOT NULL,
  qty          INT NOT NULL CHECK (qty > 0),
  unit_price   INT4 NOT NULL CHECK (unit_price >= 0),
  cost_price   INT4 CHECK (cost_price >= 0),
  subtotal     INT4 GENERATED ALWAYS AS (qty * unit_price) STORED
);
CREATE INDEX sale_sparepart_items_sale_id_idx ON sale_sparepart_items (sale_id);

-- +goose Down
DROP TABLE sale_sparepart_items;
