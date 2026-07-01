# k8s-http

A minimal HTTP server in Go, serving "Hello World!" on GET `/`.

## Build

```bash
go build -o k8s-http .
```

## Run

```bash
./k8s-http
```

Server starts on `:8080`.

```bash
curl localhost:8080
# Hello World!
```

## Run tests

```bash
go test -v
```

