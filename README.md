# Go-HTTP-Server
A go http server from scratch

##

## Storage

**Tech Stack**: Goose and sqlc.
 - goose: used to manage database migrations (./sql/schema)
 - sqlc: used to generate Go code from sql so that Go handlers can interact with the database natively. Configured in `./sqlc.yaml`.

## Authentication
