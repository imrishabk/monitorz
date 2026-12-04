CREATE TABLE monitors (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  url TEXT NOT NULL,
  interval_s INT NOT NULL DEFAULT 60 CHECK (interval_s >= 10),
  status TEXT NOT NULL DEFAULT 'unknown'
          CHECK (status IN ('up', 'down', 'unknown')),
  created_at TIMESTAMPZ NOT NULL DEFAULT now()
)
