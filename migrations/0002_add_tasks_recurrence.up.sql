ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS recurrence JSONB NOT NULL DEFAULT '{"type":"none"}'::jsonb;

DO $$
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM pg_constraint
		WHERE conname = 'chk_tasks_recurrence_type'
	) THEN
		ALTER TABLE tasks
			ADD CONSTRAINT chk_tasks_recurrence_type CHECK (
				jsonb_typeof(recurrence) = 'object'
				AND recurrence ? 'type'
				AND recurrence->>'type' IN (
					'none',
					'daily_every_n_days',
					'monthly_days',
					'specific_dates',
					'month_day_parity'
				)
			);
	END IF;
END $$;
