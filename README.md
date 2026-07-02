# k8s-http

A minimal HTTP server in Go, serving "Hello World!" on GET `/`.

Requirements:
  - Go
  - Docker
  - minikube
  - Terraform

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

## K8S

### Install minikube

Follow the installation guide on https://minikube.sigs.k8s.io/docs/start/?arch=%2Fmacos%2Farm64%2Fstable%2Fbinary+download

### Start the cluster

```bash
minikube start --container-runtime='docker' --cpus='2' --memory='2GB' --kubernetes-version=v1.35.1
```

### (Optional) Patch Netskope

This step you probably don't need, this is specific to my local setup, feel free to skip.

```bash
minikube cp <netskope-cert>.crt /usr/local/share/ca-certificates/netskope-cert.crt
minikube ssh -- sudo update-ca-certificates
minikube ssh -- sudo systemctl restart docker
```

### Deploying the app
For convenience I alias minikube:

```bash
alias k="minikube kubectl --"
```

Deploy the app:
```bash
k apply -f k8s-http-deployment.yaml
```

Test the app:
```bash
k port-forward -n default deployment/k8s-http-deployment 8080:8080
curl localhost:8080
# Hello World!
```

### Stop the cluster

```bash
minikube stop
```

## Terraform

To provision the resources, make sure, that the minikube cluster is running

```bash
terraform plan
terraform apply
```
