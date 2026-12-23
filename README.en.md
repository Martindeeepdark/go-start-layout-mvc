# Kratos HTTP starter

Use Git and Go 1.25 or newer. Run `go-start new gateway -t kratos`, then `cd gateway`. From a generated service or a fresh clone:

```sh
go test ./...
go run ./cmd/server
```

In another terminal run:

```sh
curl http://127.0.0.1:8000/health
curl -H 'Content-Type: application/json' -d '{"name":"Go"}' http://127.0.0.1:8000/hello
```

The server listens on loopback by default. Set `-addr` to change it. The entrypoint wires the greeter in internal/biz into the Kratos HTTP server in internal/server. Container builds use build/Dockerfile. [Optional CI configuration](README.md#ci镜像与通知).
