# Database Migrations

This directory contains SQL database migrations for AssetProof.

AssetProof uses [golang-migrate](https://github.com/golang-migrate/migrate) to manage PostgreSQL schema changes.

## 1. Migration Tool

Install the migration CLI:

```bash
go install -tags 'postgres' \
  github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Verify the installation:

```bash
migrate -version
```

## 2. File Naming Convention

Migration files use the following naming convention:

```text
{version}_{description}.up.sql
{version}_{description}.down.sql
```

Examples:

```text
000001_create_users_table.up.sql
000001_create_users_table.down.sql
000002_add_asset_index.up.sql
000002_add_asset_index.down.sql
```

Naming rules:

- `version` is a sequential, zero-padded number.
- `description` briefly describes the schema change.
- `.up.sql` contains the schema upgrade.
- `.down.sql` contains the corresponding rollback.

Each migration version must have both an `up` and a `down` file.

## 3. Creating Migrations

Create a new migration using:

```bash
migrate create -ext sql -dir migrations -seq create_example_table
```

This generates two files:

```text
000001_create_example_table.up.sql
000001_create_example_table.down.sql
```

Use sequential numbering to keep migrations in execution order.

## 4. Migration Guidelines

Follow these guidelines when writing migrations:

1. Keep each migration focused on one logical schema change.
2. Always provide both `up` and `down` migrations.
3. Use explicit column types and constraints.
4. Define appropriate primary keys, foreign keys, and indexes.
5. Avoid modifying previously applied migration files.
6. Do not include application data or business logic in schema migrations unless necessary.
7. Review rollback SQL carefully to avoid unintended data loss.
8. Prefer backward-compatible schema changes when possible.

### Up Migration

An `up` migration applies a schema change.

Example:

```sql
CREATE TABLE example (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### Down Migration

A `down` migration reverses the corresponding schema change.

Example:

```sql
DROP TABLE example;
```

**Warning:** A rollback may permanently delete data. Review the impact before executing it.

## 5. Running Migrations

The migration CLI requires a PostgreSQL connection URL.

Set the connection URL through an environment variable:

```bash
export DATABASE_URL='postgres://assetproof:YOUR_ENCODED_PASSWORD@localhost:5432/assetproof?sslmode=disable'
```

If the password contains special characters, URL-encode it before constructing the connection URL.

Run all pending migrations:

```bash
migrate -path migrations -database "$DATABASE_URL" up
```

Roll back the most recently applied migration:

```bash
migrate -path migrations -database "$DATABASE_URL" down 1
```

Check the current migration version:

```bash
migrate -path migrations -database "$DATABASE_URL" version
```

The migration CLI does not automatically load the project's `.env` file. Make sure the required environment variables are available in the shell before running migration commands.

Never commit database credentials or expose connection URLs in logs.

## 6. Migration Execution Policy

Database migrations are executed explicitly through migration commands.

The API application must not automatically execute migrations during startup.

This policy helps:

- Prevent multiple API instances from competing to modify the schema.
- Separate application runtime responsibilities from database schema management.
- Make database changes explicit and easier to review.
- Support controlled deployment and rollback procedures.

## 7. Migration Recovery

If a migration fails, golang-migrate may mark the database migration state as dirty.

Inspect the migration version before attempting recovery.

The `force` command can reset the recorded migration version:

```bash
migrate -path migrations -database "$DATABASE_URL" force VERSION
```

Replace `VERSION` with the intended migration version.

**Warning:** The `force` command only changes migration version metadata. It does not execute or reverse SQL statements.

Do not use it as a normal migration operation. Inspect the database schema and migration state before recovery.

## 8. Current Status

No application schema migrations have been added yet.

Initial domain tables will be introduced after the domain model is established in Phase 02.
