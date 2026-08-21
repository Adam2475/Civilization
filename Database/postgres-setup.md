# PostgreSQL setup for Civilization

This project uses PostgreSQL for the backend database. The Go backend currently opens a connection with a DSN similar to:

```go
"host=localhost port=5432 user=postgres dbname=mydb password=secret sslmode=disable"
```

Follow these steps to install PostgreSQL locally and connect it to the backend.

## 1) Install PostgreSQL

On Ubuntu/Debian:

```bash
sudo apt update
sudo apt install postgresql postgresql-contrib
```

On macOS with Homebrew:

```bash
brew install postgresql
brew services start postgresql
```

On Windows:

- Install PostgreSQL from the official installer
- Keep the default port `5432`
- Set the default superuser password to something like `secret` for local development

## 2) Start PostgreSQL

Linux:

```bash
sudo service postgresql start
```

Or:

```bash
pg_ctlcluster 14 main start
```

If needed, check status:

```bash
sudo service postgresql status
```

## 3) Create the database and user

Log in as the postgres user:

```bash
sudo -u postgres psql
```

Then run:

```sql
CREATE DATABASE mydb;
CREATE USER postgres WITH PASSWORD 'secret';
ALTER ROLE postgres WITH SUPERUSER;
GRANT ALL PRIVILEGES ON DATABASE mydb TO postgres;
```

If your system already has a postgres role and password set, you can skip the user creation step.

## 4) Verify the database exists

```bash
psql -h localhost -U postgres -d mydb -W
```

Then test:

```sql
SELECT version();
```

## 5) Backend connection

The backend in [Backend/main.go](../Backend/main.go) uses the standard PostgreSQL driver and a DSN like:

```go
"host=localhost port=5432 user=postgres dbname=mydb password=secret sslmode=disable"
```

This is passed to:

```go
db, err := sql.Open("postgres", dsn)
```

The backend needs the `lib/pq` driver imported:

```go
import _ "github.com/lib/pq"
```

## 6) Make sure the Go module is installed

From the project root:

```bash
cd Backend
go mod tidy
```

Then run the server:

```bash
go run main.go
```

## 7) Create a simple test table

In psql:

```sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);

INSERT INTO users (name) VALUES ('alice'), ('bob');
```

Then test the API endpoint:

```bash
curl http://localhost:8080/api/users
```

Expected result:

```json
[
  {"id":1,"name":"alice"},
  {"id":2,"name":"bob"}
]
```

## 8) Common issues

### Connection refused

Check that PostgreSQL is running:

```bash
sudo service postgresql status
```

### Password authentication failed

Update the postgres password:

```bash
sudo -u postgres psql
ALTER USER postgres WITH PASSWORD 'secret';
```

### Database does not exist

Create it again:

```bash
createdb -h localhost -U postgres mydb
```

## 9) Recommended local config

For local development, use this DSN pattern in the backend:

```go
const dsn = "host=localhost port=5432 user=postgres dbname=mydb password=secret sslmode=disable"
```

Keep credentials in environment variables in production, for example:

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_NAME=mydb
export DB_PASSWORD=secret
```

Then build the DSN from those values.

## 10) Summary

The required pieces are:

- PostgreSQL installed and running
- database `mydb` created
- user `postgres` with password `secret`
- backend DSN matches the local database
- Go module dependencies installed via `go mod tidy`

This is enough for the backend to connect and query PostgreSQL successfully.
