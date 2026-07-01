FROM golang:1.26 AS builder
WORKDIR /app
# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod ./
RUN go mod download
COPY . ./
RUN go build -ldflags "-linkmode 'external' -extldflags '-static'" -o server-app server.go

FROM alpine:3.23.5
WORKDIR /app
COPY --from=builder /app/server-app ./

EXPOSE 8080

CMD ["./server-app"]
