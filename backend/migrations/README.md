# Migrations

Files are `NNNNNN_name.{up,down}.sql`, applied in order by golang-migrate. golang-migrate stores ONE
version number, so a file numbered lower than the database's current version is silently skipped.

Known case: `000044_payout_controls` was applied by hand to the live database (it is at version 46).
Every statement in it is idempotent (`IF NOT EXISTS`, `DROP ... IF EXISTS`, guarded inserts), so it is
safe to re-run: `psql -f 000044_payout_controls.up.sql`. A fresh database applies 000001..000046 in
order and needs nothing special.

When several people add migrations in parallel, take the next unused number at merge time. Never
renumber a migration that has already been applied anywhere.
