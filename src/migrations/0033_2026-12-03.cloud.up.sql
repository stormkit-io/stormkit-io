-- Machines a user bought to run apps on (compute). Cloud hosting forwards the
-- requests of an app placed on one to machine_address, signed with
-- machine_secret, which is encrypted with the app secret.
CREATE TABLE IF NOT EXISTS compute_machines (
    machine_id bigserial PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    machine_address text NOT NULL,
    machine_secret text NOT NULL,
    created_at timestamp without time zone DEFAULT (now() AT TIME ZONE 'UTC') NOT NULL
);

CREATE INDEX IF NOT EXISTS compute_machines_user_id ON compute_machines (user_id);

-- The machine an app runs on. Apps from several teams of the same owner may
-- share one; hosting only uses it while its owner owns the app's team.
CREATE TABLE IF NOT EXISTS app_compute (
    app_id bigint NOT NULL PRIMARY KEY REFERENCES apps(app_id) ON DELETE CASCADE,
    machine_id bigint NOT NULL REFERENCES compute_machines(machine_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS app_compute_machine_id ON app_compute (machine_id);
