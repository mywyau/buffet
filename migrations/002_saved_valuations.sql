CREATE TABLE saved_valuation (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  cik text NOT NULL REFERENCES company,
  name text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
  created_at timestamptz NOT NULL DEFAULT now(),
  document jsonb NOT NULL,
  UNIQUE (cik, name)
);
