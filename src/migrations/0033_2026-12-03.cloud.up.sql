-- Teams whose apps run on their own machine (compute). Cloud hosting forwards
-- their requests to compute_address, signed with compute_secret, which is
-- encrypted with the app secret.
CREATE TABLE IF NOT EXISTS team_compute (
    team_id bigint NOT NULL PRIMARY KEY REFERENCES teams(team_id) ON DELETE CASCADE,
    compute_address text NOT NULL,
    compute_secret text NOT NULL,
    created_at timestamp without time zone DEFAULT (now() AT TIME ZONE 'UTC') NOT NULL
);
