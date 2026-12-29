# go-pg-sqlc-crud

Generate sqlc queries from PostgreSQL CREATE TABLE statements. The generator
uses pg_query_go to read the PostgreSQL syntax tree. It never opens a database.

```sh
go install github.com/candacelabs/go-pg-sqlc-crud@latest
go-pg-sqlc-crud generate -schema schema.sql -output generated/schema.crud.sql -update-only resolved -omit-list evidence
```

The example generates CreateTicket, GetTicket, ListTickets, UpdateTicket and
DeleteTicket. Give the output file to sqlc as a query input.

## Options

- `-name Ticket` sets the singular Go query name for one table. By default the
  generator converts snake case to Pascal case and drops a trailing s.
- `-update-only resolved` reserves the named columns for updates. Each must
  have a default. Other fields stay immutable after creation. Without this
  option, updates set all writable fields except the primary key.
- `-omit-list evidence` leaves large fields out of summaries. Get still returns
  the full row. Both column options take comma-separated names.

Use unquoted, lowercase identifiers and one primary key column declared inside
each CREATE TABLE. Serial, identity, generated and defaulted key values come
from PostgreSQL. If present, created_at and updated_at need database defaults.
Update refreshes updated_at. Lists sort newest first by created_at and then by
key, or by key alone when there is no creation timestamp.

Run `go test ./...` to check the example and invalid projections.
