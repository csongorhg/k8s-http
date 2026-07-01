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

## Docker

### Build

```bash
docker build -t k8s-http:dev .
```

### Run

```bash
docker run --rm -d -p 8080:8080 k8s-http:dev
```
