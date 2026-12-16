# Adopt Ant's migration workflow

**Goal** — Define the server schema in Go, generate reviewed SQL for SQLite and PostgreSQL, and let Ant check both databases for drift. Existing installations must keep their data and upgrade on startup without extra tools.

The [store](../../internal/server/store/store.go) uses Ant for queries and transactions. The [migration runner](../../internal/server/store/migrate.go) loads Ant's native migration directories and skips versions recorded by Bun. The [schema tests](../../internal/server/store/migrate_test.go) use Ant's `check` and `drift` commands.

Start with the target schema. The statistics defaults can wait for the upstream fix. Keep each step independently reviewable and tick it off when its completion criteria hold for both databases.

## 1. Establish the target schema

- [x] Use the registered models in `store.database` to generate a clean schema for each dialect in a disposable database. Keep a separate copy built from the existing SQL migrations.
- [x] Run Ant's native `drift` check on both pairs. Check whether it already handles type aliases, generated IDs, default expressions and the partial unique email index.
- [x] Record the remaining differences and review the generated SQL. Use `diff` to compare models with a saved snapshot and `drift` to compare a live database with its expected schema. Creating a snapshot alone changes no tables.
- [x] Settle PostgreSQL storage for unsigned values and durations before writing migrations.

| Current storage | Ant default | Decision or check |
| --- | --- | --- |
| SQLite `VARCHAR`, `TIMESTAMP`, `DOUBLE PRECISION` | `TEXT`, `DATETIME`, `REAL` | Check timestamp reads, ordering and coordinates. Rebuild only where necessary. |
| PostgreSQL unbounded `VARCHAR` | `TEXT` | Check unique constraints, indexes and defaults. |
| PostgreSQL `BIGINT` for Go `uint64` | `NUMERIC(20,0)` | Use Ant’s mapping and keep Go’s `uint64` range. |
| PostgreSQL `BIGINT` nanoseconds for Go `time.Duration` | `INTERVAL` | Use `INTERVAL`. Truncate fractional microseconds when converting existing nanosecond values. |

**Done when** each remaining difference has an explicit conversion or a documented reason to retain the existing storage. Avoid global test substitutions that would also mask mistakes in future tables.

### Findings from the target schema comparison

The pinned Ant commit `90283b1` generated SQL for all 24 tables on both dialects. Both fresh databases passed native `drift` against the models. The same check against databases built from the existing migrations reported 55 differences on SQLite and 35 on PostgreSQL.

- SQLite's generated conversion rebuilds 18 tables, including the accounts table and its partial unique email index. The rebuilds for tables with autoincrement copy the counters from `sqlite_sequence`.
- PostgreSQL's native check handled the existing generated IDs, equivalent default expressions and the partial email index without a separate difference. Its type changes still need review, especially for locks during deployment.
- PostgreSQL stored and returned a statistic with `uint64(1 << 63)` in `NUMERIC(20,0)` through the real store. The generated conversions cover four unsigned fields.
- PostgreSQL's generated conversions for `game_stats.game_time` and `game_stats.leg_time` divide nanoseconds by 1,000 before constructing the interval. A store round trip of 1,234,567,890 ns returned 1,234,567,000 ns.
- PostgreSQL returned `cached plan must not change result type` when a connection reused a prepared query from before the type changes. Plan the rollout around restarting older replicas and recycling their connections.
- Both drafts would drop the four statistics defaults absent from the models while the SQLite fix is deferred. Preserve those defaults when preparing the production migrations.

The draft conversions passed native drift on both disposable databases after reopening the store. A sample account retained its timestamp, a sample result retained its points and expected duration, and new accounts did not reuse a deleted ID. The draft removed the four defaults as reported above, so it only establishes feasibility. Production migrations must preserve them while the SQLite fix is pending.

## 2. Upgrade existing databases safely

- [x] Before trying an upgrade, back up representative databases and verify that the backups restore. Include partially migrated and fully migrated Bun installations, plus databases opened by the Ant experiment.
- [x] Add forward migrations for both dialects. Preserve released SQL, version numbers and checksums. Review generated drops, renames, required columns and data conversions by hand.
- [x] On SQLite, preserve IDs, autoincrement counters, constraints and indexes across table rebuilds. On PostgreSQL, verify duration units, microsecond truncation and conversion of missing durations to zero with known values. Check compatibility with older replicas before a rolling deployment.
- [x] Compare accounts, games, settings, dart positions and statistics before and after the upgrade. Check that the next insert gets a fresh ID and that restarting applies nothing twice.

**Done when** a fresh install and every supported upgrade path converge on the same schema with the expected data. Document any necessary deployment precautions before rollout.

The paired `ant_column_types` migrations retain the existing SQL history and the four statistics defaults. The schema comparison uses Ant's canonical schema and reconciliation. The four defaults are the only model overrides still needed by that test. The `fill_missing_game_stats` migrations replace missing counters and durations with zero and make those columns required. Both statistics queries read directly into the Ant model. The player and dart migrations also make `players.color` and `darts.number` required. Missing colors use the empty string and missing numbers use zero, matching the models. Optional values with a distinct meaning, such as dart positions, remain nullable.

Backup and restore were verified before the upgrade using disposable databases on both dialects. The fixtures covered partial Bun history, full Bun history and Ant history before the type conversion. SQLite used `VACUUM INTO`. PostgreSQL used `pg_dump` and restored into a separate database.

PostgreSQL must start with new connections for this upgrade. Stop all replicas and back up the database before starting the new version. See [server updates](../../cmd/darts-o-mat/README.md#updates).

## 3. Use Ant's migration layout and generator

- [x] Configure a separate migration directory and snapshot per dialect. Verify the layout with the pinned Ant version. Keep SQL and snapshots in version control and embed everything the server needs at startup.
- [x] Move existing files without changing their contents or version identities. Verify history recognition before removing the custom `migrationSource`. Defer squashing until upgrades from every supported version are covered.
- [x] Evaluate Ant's `baseline` for importing Bun history. It records every version up to the requested version, so it only fits a verified contiguous prefix. Server startup keeps using the individual versions listed in `bun_migrations`, which also handles gaps and needs no separate import.
- [x] Add `make migrations NAME=describe_change` to run Ant's `diff` for both dialects. Keep hand-written data changes alongside the generated DDL.
- [x] Preserve PostgreSQL startup serialization, cancellation behavior and the single-process SQLite setup.

Layout under `internal/server/store/migrations/`

```text
sqlite/versions/
    <version>_<name>.sql
    schema.snapshot.json
postgres/versions/
    <version>_<name>.sql
    schema.snapshot.json
```

**Done when** one model edit generates both SQL files and snapshots, a second run produces no changes, and startup needs neither a migration CLI nor network access to download tools.

The 30 existing versions per dialect retain their names in Ant's history and their SQL checksums. The filename suffix is now `.up.sql`. The two snapshots describe the Go models. The four defaults from the deferred SQLite fix still exist in live databases and remain outside the snapshots until the models can declare them.

## 4. Replace the custom schema comparison

- [x] Run Ant's native `drift` check for both dialects in CI. Keep the four existing statistics defaults during the schema conversion. Until the deferred fix lands, use a temporary snapshot that retains those defaults if needed for drift checks. Also check that snapshots match the Go models so a missing migration cannot pass unnoticed.
- [x] Deliberately change a column, a default and an index in disposable databases. Confirm the checks report each mismatch, then remove the manual schema rewrites they supersede.
- [x] Retain coverage for legacy upgrades, restart safety, concurrent PostgreSQL startup, transaction rollback and mixed statistics batches.
- [x] Run `go test ./...` and `go vet ./...`. Follow the [server instructions](../../internal/server/AGENTS.md#testing) to enable the PostgreSQL tests on an isolated instance. Verify the server still builds with `CGO_ENABLED=0`.
- [x] Update the [database documentation](../../internal/server/AGENTS.md#database), the [server TODO](../../internal/server/TODO.md#technical) and the Nix dependency hash if dependencies changed.

**Done when** both databases pass native drift checks and intentional discrepancies fail. Keep any unavoidable exception narrow and explain it where it is implemented.

The existing CI test job runs both dialects through `go test ./...`. The tests check the committed snapshots against the Go models and check the migrated databases against those snapshots. For drift only, a copy of the snapshot carries the four deferred SQL defaults. The default expressions remain subject to drift detection.

## Deferred SQLite fix for statistics defaults

- [ ] Check [Ant issue #372](https://github.com/skudra-go/ant/issues/372) and [PR #416](https://github.com/skudra-go/ant/pull/416). Prefer a released fix. If it is pending, try the patch locally before changing the pinned dependency.
- [ ] Restore the model defaults for `discipline` in `game_stats`, `tournament_stats` and `quits`, and for `bots` in `game_stats`.
- [ ] Exercise `InsertMany` with `ON CONFLICT DO NOTHING`. Mix zero and explicit values in both orders, repeat a key and read the results back.
- [ ] Remove the statistics default overrides from the schema tests once the writes work.

**Done when** SQLite accepts the batches, explicit values survive, and duplicate results leave the original rows unchanged. SQLite does not allow `DEFAULT` as a cell in a `VALUES` list. The proposed fix groups compatible rows and omits defaulted columns.

## Routine for future schema changes

1. Edit the Go model and register any new table.
2. Generate migrations for both dialects.
3. Review both SQL files and add any required data changes.
4. Verify fresh installs, upgrades and drift checks.
5. Commit models, SQL and snapshots together.

The dedicated [pgx notification bus](../../internal/server/store/bus.go) stays in place. Application-specific data changes, such as assigning the first administrator, remain explicit SQL.

[Ant migration guide](https://skudra.net/migrations/overview) · [Ant migration CLI](https://github.com/skudra-go/ant/blob/main/migrate/cli.go)
