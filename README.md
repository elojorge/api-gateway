# API Gateway

Microservices API gateway built with Go for routing and load balancing.

## Features

- Request routing and load balancing
- Rate limiting
- Authentication/Authorization
- Request/Response transformation
- Circuit breaker
- Health checks
- Metrics and monitoring
- API versioning

## Installation

```bash
git clone git@github.com:elojorge/api-gateway.git
cd api-gateway
go mod download
```

## Building

```bash
go build -o api-gateway
```

## Running

```bash
./api-gateway
```

## Configuration

```yaml
gateway:
  port: 8000
  
routes:
  - path: /api/users
    target: http://users-service:3001
  - path: /api/products
    target: http://products-service:3002
  - path: /api/orders
    target: http://orders-service:3003
```

## Tech Stack

- Go 1.21+
- Gin framework
- Prometheus (metrics)

## License

MIT License
