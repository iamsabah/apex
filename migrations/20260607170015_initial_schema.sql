-- +goose Up

-- enable ltree extension
CREATE EXTENSION ltree;

-- define custom status
CREATE TYPE status AS ENUM ('pending', 'running', 'completed', 'failed');

--
-- workflows schema
-- tracks the overall job
--
CREATE TABLE IF NOT EXISTS workflows(
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  name text NOT NULL,
  status status DEFAULT 'pending',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

--
-- steps schema
-- tracks the individual pieces of a workflow
--
CREATE TABLE IF NOT EXISTS steps(
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  workflow_id uuid NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
  payload jsonb NOT NULL,
  result jsonb,
  status status DEFAULT 'pending',
  dependencies ltree NOT NULL,
  retries integer DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS steps;
DROP TABLE IF EXISTS workflows;

DROP TYPE status;
DROP EXTENSION ltree;
