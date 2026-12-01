### Fixed

- Make the Postgres accounts schema upgrade fixtures remove v4 real-name columns before replaying v1 and v2 migrations, keeping compliance upgrades deterministic and idempotent in CI.
