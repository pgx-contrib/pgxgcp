# pgxgcp

[![CI](https://github.com/pgx-contrib/pgxgcp/actions/workflows/ci.yml/badge.svg)](https://github.com/pgx-contrib/pgxgcp/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/pgx-contrib/pgxgcp)](https://github.com/pgx-contrib/pgxgcp/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/pgx-contrib/pgxgcp.svg)](https://pkg.go.dev/github.com/pgx-contrib/pgxgcp)
[![License](https://img.shields.io/github/license/pgx-contrib/pgxgcp)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![pgx](https://img.shields.io/badge/pgx-v5-blue)](https://github.com/jackc/pgx)
[![GCP](https://img.shields.io/badge/GCP-Cloud_SQL-4285F4)](https://cloud.google.com/sql)

Google Cloud SQL Connector for [pgx v5](https://github.com/jackc/pgx).

> Looking for Firestore, Datastore, or Cloud Storage query caching? Those backends moved to [`github.com/pgx-contrib/pgxcache/pgxfirestore`](https://github.com/pgx-contrib/pgxcache/tree/main/pgxfirestore), [`github.com/pgx-contrib/pgxcache/pgxdatastore`](https://github.com/pgx-contrib/pgxcache/tree/main/pgxdatastore), and [`github.com/pgx-contrib/pgxcache/pgxgcs`](https://github.com/pgx-contrib/pgxcache/tree/main/pgxgcs).

## Features

- **Cloud SQL Connector** — connect to Cloud SQL instances via `pgx.ConnConfig.BeforeConnect` using the Cloud SQL Go Connector dialer
- **Functional `Option` API** — `WithDialerOptions`, `WithDialOptions`, `WithInstanceConnectionName`

## Installation

```bash
go get github.com/pgx-contrib/pgxgcp
```

## Usage

### Connector (Cloud SQL)

The `Connector` uses the Cloud SQL Proxy dialer to connect to Cloud SQL instances. It hooks into `pgx.ConnConfig.BeforeConnect` and configures `DialFunc` to dial the Cloud SQL instance that the host names, or the one of `WithInstanceConnectionName`.

The host names an instance as on Cloud Run:

```
postgres://user@/database?host=/cloudsql/project:region:instance
```

pgx uses no TLS of its own with such a host, as the dialer has its own. A bare `host=project:region:instance` works too, with `sslmode=disable`.

With any other host the connector does nothing, and needs no Google credentials: the same code connects to a local database. They are read at the first connection to an instance, or by `NewConnector` when it has `WithInstanceConnectionName`. To dial an instance by a DNS name, use that option.

```go
config, err := pgxpool.ParseConfig(os.Getenv("PGX_DATABASE_URL"))
if err != nil {
    panic(err)
}

ctx := context.Background()
// Create a new pgxgcp.Connector
connector, err := pgxgcp.NewConnector(ctx)
if err != nil {
    panic(err)
}
defer connector.Close()

// Set BeforeConnect hook to connector.BeforeConnect
config.BeforeConnect = connector.BeforeConnect

// Create a new pgxpool with the config
conn, err := pgxpool.NewWithConfig(ctx, config)
if err != nil {
    panic(err)
}
defer conn.Close()

rows, err := conn.Query(ctx, "SELECT * from organization")
if err != nil {
    panic(err)
}
defer rows.Close()

type Organization struct {
    Name string `db:"name"`
}

for rows.Next() {
    organization, err := pgx.RowToStructByName[Organization](rows)
    if err != nil {
        panic(err)
    }
    fmt.Println(organization.Name)
}
```

## Development

### DevContainer

Open in VS Code with the Dev Containers extension. The environment provides Go
and Nix automatically.

### Nix

```bash
nix develop          # enter shell with Go
go tool ginkgo run -r
```

### Run tests

```bash
# Unit tests only (no database required)
go tool ginkgo run -r --race

# With integration tests
export PGXGCP_CLOUD_SQL_INSTANCE="project:region:instance"
go tool ginkgo run -r --race
```

## License

[MIT](LICENSE)
