package database

const postgresSchema = `
CREATE TABLE users
(
    id         SERIAL PRIMARY KEY,
    username   TEXT NOT NULL,
    password   TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (username)
);

/*Stores information about the devices associated with each API key.*/
CREATE TABLE api_key
(
    name       TEXT,
    key        TEXT PRIMARY KEY,
    scopes     TEXT []   DEFAULT '{}' NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

/*Manages notifications for various events*/
CREATE TABLE notification
(
	id         SERIAL PRIMARY KEY,
	name       TEXT,
	type       TEXT,
	enabled    BOOLEAN,
	events     TEXT []   DEFAULT '{}' NOT NULL,
	token      TEXT,
	api_key    TEXT,
	webhook    TEXT,
	title      TEXT,
	icon       TEXT,
	host       TEXT,
	username   TEXT,
	password   TEXT,
	channel    TEXT,
	rooms      TEXT,
	targets    TEXT,
	devices    TEXT,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE sync_data
(
	id SERIAL PRIMARY KEY,
	user_api_key TEXT UNIQUE,

	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

	data BYTEA NOT NULL,
	data_etag TEXT NOT NULL,

	FOREIGN KEY (user_api_key) REFERENCES api_key (key) ON DELETE CASCADE
);

CREATE TABLE sync_history (
  id SERIAL PRIMARY KEY,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  direction TEXT NOT NULL,
  api_key_name TEXT NOT NULL DEFAULT '',
  result TEXT NOT NULL,
  status_code INTEGER NOT NULL DEFAULT 0,
  size_bytes INTEGER NOT NULL DEFAULT 0,
  duration_ms INTEGER NOT NULL DEFAULT 0,
  client_ip TEXT,
  user_agent TEXT,
  device_name TEXT,
  error TEXT,
  etag_result TEXT
);
CREATE INDEX IF NOT EXISTS idx_sync_history_created_at ON sync_history(created_at);
CREATE INDEX IF NOT EXISTS idx_sync_history_direction ON sync_history(direction);
CREATE INDEX IF NOT EXISTS idx_sync_history_api_key_name ON sync_history(api_key_name);
CREATE INDEX IF NOT EXISTS idx_sync_history_result ON sync_history(result);
`

var postgresMigrations = []string{
	"",
	`
	CREATE TABLE notification
	(
		id         SERIAL PRIMARY KEY,
		name       TEXT,
		type       TEXT,
		enabled    BOOLEAN,
		events     TEXT []   DEFAULT '{}' NOT NULL,
		token      TEXT,
		api_key    TEXT,
		webhook    TEXT,
		title      TEXT,
		icon       TEXT,
		host       TEXT,
		username   TEXT,
		password   TEXT,
		channel    TEXT,
		rooms      TEXT,
		targets    TEXT,
		devices    TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
`,
	`
	CREATE TABLE sync_lock
	(
	id SERIAL UNIQUE ,
	user_api_key TEXT UNIQUE,
	acquired_by TEXT UNIQUE,
	last_sync TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	status TEXT NOT NULL DEFAULT 'unknown',
	retry_count INT NOT NULL DEFAULT 0,
	acquired_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	expires_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	CONSTRAINT sync_lock_pkey PRIMARY KEY (id)
	);
`,
	`
	ALTER TABLE sync_lock ADD FOREIGN KEY (user_api_key) REFERENCES api_key (key) ON DELETE CASCADE  ON UPDATE CASCADE;
`,
	`
    UPDATE sync_lock SET status = 'success' WHERE status = 'pending';
`,
	`
    ALTER TABLE sync_lock DROP CONSTRAINT IF EXISTS sync_lock_acquired_by_key;
`,
	`	DO $$
BEGIN
    -- Check if the column exists
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'public'  -- or your specific schema if not default
        AND table_name = 'manga_sync'
        AND column_name = 'device_id'
    ) THEN
        -- Add the column if it does not exist
        ALTER TABLE manga_sync ADD COLUMN device_id TEXT NOT NULL DEFAULT '';
    END IF;
END $$;

`,
	`
	CREATE TABLE sync_data
	(
		id SERIAL PRIMARY KEY,
		user_api_key TEXT UNIQUE,

		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

		data BYTEA NOT NULL,
		data_etag TEXT NOT NULL,

		FOREIGN KEY (user_api_key) REFERENCES api_key (key) ON DELETE CASCADE
	)
`,
	`
	DROP TABLE IF EXISTS manga_data;
	DROP TABLE IF EXISTS manga_sync;
	DROP TABLE IF EXISTS sync_lock;
`,
	`
	CREATE TABLE sync_history (
	  id SERIAL PRIMARY KEY,
	  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	  direction TEXT NOT NULL,
	  api_key_name TEXT NOT NULL DEFAULT '',
	  result TEXT NOT NULL,
	  status_code INTEGER NOT NULL DEFAULT 0,
	  size_bytes INTEGER NOT NULL DEFAULT 0,
	  duration_ms INTEGER NOT NULL DEFAULT 0,
	  client_ip TEXT,
	  user_agent TEXT,
	  device_name TEXT,
	  error TEXT,
	  etag_result TEXT
	);
	CREATE INDEX IF NOT EXISTS idx_sync_history_created_at ON sync_history(created_at);
	CREATE INDEX IF NOT EXISTS idx_sync_history_direction ON sync_history(direction);
	CREATE INDEX IF NOT EXISTS idx_sync_history_api_key_name ON sync_history(api_key_name);
	CREATE INDEX IF NOT EXISTS idx_sync_history_result ON sync_history(result);
	`,
}
