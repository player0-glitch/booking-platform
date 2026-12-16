-- +goose Up
CREATE TABLE IF NOT EXISTS booking_series(
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  organisation_id UUID NOT NULL REFERENCES organisations(id),
  customer_id UUID NOT NULL REFERENCES customers(id),
  service_id UUID NOT NULL REFERENCES services(id),
  frequency TEXT CHECK (frequency IN('daily','weekly','monthly')),
  -- defines every N units in the series
  interval INT ,
  --used to calculate future dates 
  --counts the number of fixed bookings a customer wants
  requested_count INT CHECK(requested_occurence_count > 1),
  timezone TEXT NOT NULL,
  starts_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  ends_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ,
);

CREATE INDEX IF NOT EXISTS organisation_id_idx 
  ON booking_series(organisation_id);
CREATE INDEX IF NOT EXISTS customer_id_idx 
  ON booking_series(customer_id);
CREATE INDEX IF NOT EXISTS service_id_idx 
  ON booking_series(service_id);

-- +goose Down
-- DROP TABLE IF EXISTS booking_occurences;
DROP INDEX IF EXISTS service_id_idx;
DROP INDEX IF EXISTS customer_id_idx;
DROP INDEX IF EXISTS organisation_id_idx;
DROP TABLE IF EXISTS booking_series;

