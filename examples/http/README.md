# HTTP server examples

Each server is a WSL/SWSL **container**: beans for CORS, routes and the listener
boot in dependency order, and a `go` bean serves in the background until Ctrl-C
(graceful shutdown). Route handlers are ordinary workflows in `handlers/`;
routes and CORS live in `consts.wsl`.

| File | Shows |
|---|---|
| `01_hello_server.wsl` | smallest server: Cors → Routes, Listener, `go` Server |
| `02_hello_server.swsl` | the same in SWSL, one line per bean |
| `03_custom_404.wsl` | custom not-found workflow (`needs NotFound`) |

Run from anywhere (`kue run` passes the file's directory as `$args.workflowDir`):

```bash
kue run examples/http/01_hello_server.wsl port=8080
# in another terminal
curl localhost:8080/hello
curl localhost:8080/hello/anar
curl -X POST -d '{"message":"hi"}' localhost:8080/echo
```

`port` defaults to 8080. `kue run <file> --check` validates a server and lists
the modules it needs without starting it.
