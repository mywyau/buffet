CREATE TABLE company (
  cik text PRIMARY KEY CHECK (cik ~ '^[0-9]{10}$'),
  name text NOT NULL, sic text NOT NULL, industry text NOT NULL,
  tickers text[] NOT NULL, exchanges text[] NOT NULL,
  source text NOT NULL CHECK (source IN ('fixture','sec')),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE security (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  cik text NOT NULL REFERENCES company, designation text NOT NULL,
  UNIQUE (cik, designation)
);
CREATE TABLE raw_document (
  hash text PRIMARY KEY CHECK (length(hash)=64), object_key text NOT NULL UNIQUE,
  byte_count integer NOT NULL, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE source_capture (
  cik text NOT NULL REFERENCES company, endpoint text NOT NULL,
  hash text NOT NULL REFERENCES raw_document, first_seen timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY(cik,endpoint,hash)
);
CREATE TABLE observation (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, cik text NOT NULL REFERENCES company,
  security_id bigint REFERENCES security, metric text NOT NULL, taxonomy_tag text NOT NULL,
  priority integer NOT NULL, period_start date, period_end date NOT NULL, fy integer, fp text,
  form text NOT NULL, accession text NOT NULL, filed date NOT NULL, available_at timestamptz NOT NULL,
  availability_basis text NOT NULL, currency text, unit text NOT NULL,
  original_value numeric NOT NULL, value numeric NOT NULL, raw_hash text NOT NULL REFERENCES raw_document,
  submission_hash text REFERENCES raw_document,
  mapping_version integer NOT NULL DEFAULT 1, ingested_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE NULLS NOT DISTINCT(cik,metric,taxonomy_tag,period_start,period_end,accession,unit,original_value,available_at,mapping_version)
);
CREATE INDEX observation_snapshot ON observation(cik,available_at,period_end);
CREATE TABLE import_job (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, cik text NOT NULL, provider text NOT NULL,
  status text NOT NULL DEFAULT 'queued' CHECK(status IN ('queued','running','succeeded','failed')),
  submitted_at timestamptz NOT NULL DEFAULT now(), started_at timestamptz, finished_at timestamptz,
  detail text NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX one_active_import ON import_job(cik,provider) WHERE status IN ('queued','running');

CREATE TABLE job_document (
  job_id bigint NOT NULL REFERENCES import_job,
  endpoint text NOT NULL, hash text NOT NULL REFERENCES raw_document,
  PRIMARY KEY (job_id,endpoint)
);
ALTER TABLE observation ADD COLUMN import_job_id bigint NOT NULL REFERENCES import_job;
