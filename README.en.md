# Gin MVC starter

Use Go 1.24 or newer. Run `go-start new shop -t mvc` and `cd shop`. From a generated project or a clone, run `go test ./...` and `go run ./cmd/server`.

In another terminal create a user.

```sh
curl -H 'Content-Type: application/json' -d '{"username":"alex","email":"alex@example.org"}' http://127.0.0.1:8080/api/v1/users/create
```

The default in-memory store resets on exit. See cmd/server for explicit wiring and tests. To use MySQL or PostgreSQL, copy config.yaml.example to config.yaml, configure a development database and run `go run ./cmd/server -config config.yaml -migrate` once. Start with `go run ./cmd/server -config config.yaml`. The container expects /app/config.yaml. Add authentication and authorization before exposing this demo publicly.


## Extending the example

Define API types in `internal/dto`. UserController receives UserService directly. The service maps storage models to explicit responses. Patches preserve omitted fields and accept an explicit zero status. Run `go test -race ./...` to exercise concurrent changes to the same record.
