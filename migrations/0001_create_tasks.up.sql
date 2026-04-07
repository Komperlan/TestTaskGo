CREATE TABLE IF NOT EXISTS tasks (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	recurrence JSONB NOT NULL DEFAULT '{"type":"none"}'::jsonb,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	CONSTRAINT chk_tasks_recurrence_type CHECK (
		jsonb_typeof(recurrence) = 'object'
		AND recurrence ? 'type'
		AND recurrence->>'type' IN (
			'none',
			'daily_every_n_days',
			'monthly_days',
			'specific_dates',
			'month_day_parity'
		)
	)
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
