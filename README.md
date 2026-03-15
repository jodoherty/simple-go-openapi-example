# Simple API example

This repository is just a small example I put together for creating an API in
Go from an OpenAPI 3.0 specification.

The workflow for this repository is simple:

1. Edit `openapi.yml`
2. Run `go generate ./...`
3. Edit the implementation code in `./internal/api`

You can run the project like so:

```
go run ./main.go
```

Once running, you can view the documentation at http://127.0.0.1:8000/docs/

