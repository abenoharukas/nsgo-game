# Agent Note: Keep Postgres accounts migration fixtures at their declared schema version

Status: implemented

## Problem

The China compliance branch added real-name columns and the monthly-spend table in accounts schema version 4. The Postgres upgrade tests downgrade only the older columns before setting `accounts_schema.version` to 1 or 2. Reopening those fixtures therefore reruns `ADD COLUMN realname_status` against a column that is still present, so the migration tests fail with a duplicate-column error.

## Decision

Update the version 1 and version 2 Postgres fixtures to remove the version 4 real-name columns and `account_monthly_spend` table before lowering the schema version. Keep the migration SQL unchanged and make the fixture accurately represent the historical schema it claims to model.

## Alternatives considered

- Make every `ALTER TABLE ... ADD COLUMN` probe the catalog first: rejected because it would add dialect-specific migration machinery for a test-fixture inconsistency, while SQLite and Postgres have different conditional DDL support.
- Ignore the duplicate-column error: rejected because it masks whether upgrades from real historical schemas work.

## Consequences

The Postgres v1 and v2 upgrade tests now exercise the complete v1/v2-to-v4 path without pre-existing v4 columns. The migration remains explicit and the fixture stays aligned with the schema version it sets.

## Verification

`go tool nsgo check ./pkg/online/accounts/...` and `go tool nsgo test ./pkg/online/accounts/...` pass; Postgres tests remain skipped when `ACCOUNTS_POSTGRES_DSN` is unset.
