# Gator - A Blog Aggregator

Gator is a blog aggregator written in Go. Its features come from a guided lesson on [Boot.dev](https://www.boot.dev/courses/build-blog-aggregator-golang).

## Database config

Rather than run Postgres locally (using Ubuntu Noble), I'll be install only the psql client:

```bash
sudo apt update
sudo apt install postgresql-client
```

Run PostgreSQL in Docker:

```bash
# heredoc to create the docker compose file
cat << 'eof' > docker-compose.yaml
services:
  postgres:
    image: postgres:16
    environment:
      POSTGRES_PASSWORD: postgres
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data

volumes:
  pgdata:
eof

# launch the postgres server
docker compose up -d

# show the docker compose logs
docker compose logs

# tail them if you're interested in keeping tabs
docker compose logs -f
```

Connect from host:

```bash
# provide password by environment (the production password will a bit less guessable)
export PGPASSWORD=postgres

# connect using arguments
psql -h localhost -U postgres

# ... or connect using a connection string
psql "postgres://postgres:@localhost:5432/gator"
```

## Migrations

First crack at migration

```bash
# get to where the migrations are
cd sql\schema

# this attempt will fail due to SSL and lack of a password
goose postgres "postgres://postgres:@localhost:5432/gator" up

# disable SSL mode and put in the password
goose postgres \
  "postgres://postgres:${PGPASSWORD}@localhost:5432/gator?sslmode=disable" \
  up

```