# Gator - A Blog Aggregator

Gator is a blog aggregator written in Go. Its features come from a guided lesson on [Boot.dev](https://www.boot.dev/courses/build-blog-aggregator-golang).

## Dependencies and Assumptions

This program is written in Golang, and it expects access to a Postgres database. 

I'm going to assume (out of laziness) that you're running on a variant of Linux, and that you've got Docker installed on it so that you can host this and other databases without polluting your daily driver.

## Quick Start

Install the Postgres client (without installing the server):

```bash
sudo apt update
sudo apt install postgresql-client
```

Run a PostgreSQL server in docker:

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
```

Create your gator database:

```bash
# provide password by environment variable
export PGPASSWORD=postgres

# access the Postgres shell in your container
psql "postgres://postgres:@localhost:5432"

# at prompt `postgres=#`
CREATE DATABASE gator;

# connect to gator
\c gator

# at prompt `gator=#`
ALTER USER postgres PASSWORD 'postgres';
```

Run migrations:


```bash
# install goose
go install github.com/pressly/goose/v3/cmd/goose@latest

# get to where the migrations are
cd sql\schema

# assuming you have exported the passsword
goose postgres \
  "postgres://postgres:${PGPASSWORD}@localhost:5432/gator?sslmode=disable" \
  up
```

Build and run the program:

```bash
# from the root of the project
go build -o gator

# install to your machine
go build -o gator && mv gator "$GOPATH/bin/"

# create a config file
export PGPASSWORD=postgres
cat << eof > ~/.gatorconfig.json
{"db_url":"postgres://postgres:${PGPASSWORD}@localhost:5432/gator?sslmode=disable"}
eof

# run without a command
gator

```

## Command Reference

### Public Commands

| Command | Usage | Description |
|---------|-------|-------------|
| `register` | `gator register <username>` | Create a new user and set as current user |
| `login` | `gator login <username>` | Set the current user |

### Authenticated Commands

These commands require a logged-in user.

| Command | Usage | Description |
|---------|-------|-------------|
| `users` | `gator users` | List all users, marking the current user |
| `reset` | `gator reset` | Delete all users (cascades to feeds, follows, and posts) |
| `addfeed` | `gator addfeed <name> <url>` | Register an RSS feed and auto-follow it |
| `feeds` | `gator feeds` | List all feeds with their creator |
| `follow` | `gator follow <url>` | Follow an existing feed by URL |
| `unfollow` | `gator unfollow <url>` | Unfollow a feed by URL |
| `following` | `gator following` | List feeds the current user follows |
| `browse` | `gator browse [limit]` | Show posts from followed feeds (default: 2) |
| `agg` | `gator agg <interval> [max_duration]` | Continuously fetch feeds at the given interval (e.g. `1m`, `30s`). Optionally stops after max_duration. Ctrl-C to stop. |

