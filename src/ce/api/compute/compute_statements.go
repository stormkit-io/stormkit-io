package compute

type statement struct {
	ownedApps       string
	registerMachine string
}

var stmt = &statement{
	ownedApps: `
		SELECT a.app_id
		FROM apps a
		INNER JOIN teams t ON t.team_id = a.team_id
		WHERE
			a.app_id = ANY($1) AND
			a.deleted_at IS NULL AND
			t.deleted_at IS NULL AND
			t.user_id = $2
	`,

	// Inserts the machine and places the apps on it in one statement, so a
	// failed placement leaves no machine behind. An app already on another
	// machine moves to this one.
	registerMachine: `
		WITH m AS (
			INSERT INTO compute_machines (user_id, machine_address, machine_secret)
			VALUES ($1, $2, $3)
			RETURNING machine_id
		), p AS (
			INSERT INTO app_compute (app_id, machine_id)
			SELECT UNNEST($4::bigint[]), m.machine_id FROM m
			ON CONFLICT (app_id) DO UPDATE SET machine_id = EXCLUDED.machine_id
		)
		SELECT machine_id FROM m
	`,
}
