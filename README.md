# Go Microservices Application

A microservices application built with Go, PostgreSQL, and Docker Compose. This application demonstrates a microservices architecture with an API Gateway, core services with inter-service communication using both HTTP REST and gRPC protocols.

## Architecture

### Services

1. **API Gateway Service** (`gateway-service`)
   - Single entry point for all API requests
   - Routes requests to appropriate microservices
   - Supports both HTTP REST and gRPC endpoints
   - Port: 5000 (exposed as 8000)

2. **User Service** (`user-service`)
   - Manages user data (CRUD operations)
   - PostgreSQL database: `user_db`
   - Dual protocol: HTTP (port 5001) + gRPC (port 50051)

3. **Product Service** (`product-service`)
   - Manages product catalog (CRUD operations)
   - PostgreSQL database: `product_db`
   - Dual protocol: HTTP (port 5002) + gRPC (port 50052)

4. **Order Service** (`order-service`)
   - Manages orders
   - Demonstrates inter-service communication by validating users and products
   - Uses gRPC with HTTP fallback
   - PostgreSQL database: `order_db`
   - Port: 5003 (HTTP only)

## Prerequisites

- Docker and Docker Compose installed
- Go 1.21+ (for local development)
- Protocol Buffers compiler (`protoc`) (for local development)

## Getting Started

1. **Clone the repository** (if applicable):
   ```bash
   git clone <repository-url>
   cd go-microservice-app
   ```

2. **Start all services**:
   ```bash
   docker-compose up --build
   ```

   This will:
   - Build all Docker images
   - Start PostgreSQL database
   - Initialize databases
   - Start all microservices

3. **Access the application**:
   - API Gateway: http://localhost:8000
   - Health checks:
     - Gateway: http://localhost:8000/health
     - User Service: http://localhost:8000/api/users (via gateway)

## API Endpoints

All API requests go through the Gateway at `http://localhost:8000/api`

### Users (HTTP REST)
- `GET /api/users` - Get all users
- `GET /api/users/:id` - Get user by ID
- `POST /api/users` - Create user
  ```json
  {
    "name": "John Doe",
    "email": "john@example.com"
  }
  ```
- `PUT /api/users/:id` - Update user
- `DELETE /api/users/:id` - Delete user

### Users (gRPC via Gateway)
- `GET /api/grpc/users` - Get all users via gRPC
- `GET /api/grpc/users/:id` - Get user by ID via gRPC
- `POST /api/grpc/users` - Create user via gRPC

### Products (HTTP REST)
- `GET /api/products` - Get all products
- `GET /api/products/:id` - Get product by ID
- `POST /api/products` - Create product
  ```json
  {
    "name": "Product Name",
    "price": 29.99,
    "description": "Product description"
  }
  ```
- `PUT /api/products/:id` - Update product
- `DELETE /api/products/:id` - Delete product

### Products (gRPC via Gateway)
- `GET /api/grpc/products` - Get all products via gRPC
- `GET /api/grpc/products/:id` - Get product by ID via gRPC
- `POST /api/grpc/products` - Create product via gRPC

### Orders
- `GET /api/orders` - Get all orders
- `GET /api/orders/:id` - Get order by ID
- `POST /api/orders` - Create order (validates user and product exist)
  ```json
  {
    "user_id": 1,
    "product_id": 1,
    "quantity": 2
  }
  ```

## Inter-Service Communication

The Order Service demonstrates inter-service communication:
- When creating an order, it validates that the user exists by calling the User Service (via gRPC with HTTP fallback)
- It validates that the product exists and retrieves the price from the Product Service (via gRPC with HTTP fallback)
- The total price is calculated based on the product price and quantity

## Project Structure

```
go-microservice-app/
├── proto/
│   ├── user.proto
│   └── product.proto
├── services/
│   ├── gateway-service/
│   │   ├── main.go
│   │   ├── go.mod
│   │   └── Dockerfile
│   ├── user-service/
│   │   ├── main.go
│   │   ├── go.mod
│   │   └── Dockerfile
│   ├── product-service/
│   │   ├── main.go
│   │   ├── go.mod
│   │   └── Dockerfile
│   └── order-service/
│       ├── main.go
│       ├── go.mod
│       └── Dockerfile
├── docker-compose.yml
└── README.md
```

## Development

### Running Individual Services Locally

You can run services individually for development:

1. **Generate proto code**:
   ```bash
   # Install protoc and Go plugins
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   
   # Generate code for user service
   cd services/user-service
   protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       ../../proto/user.proto
   ```

2. **Run the service**:
   ```bash
   go mod download
   go run main.go
   ```

### Database Access

To access PostgreSQL database directly:

```bash
# Connect to PostgreSQL
docker exec -it go-microservice-app-postgres-db-1 psql -U postgres

# List databases
\l

# Connect to specific database
\c user_db
\c product_db
\c order_db
```

## Stopping Services

```bash
docker-compose down
```

To remove volumes (data will be lost):
```bash
docker-compose down -v
```

## Health Checks

All services expose a `/health` endpoint:
- Gateway: `http://localhost:8000/health`
- User Service: `http://localhost:8000/api/users` (via gateway)

## Testing

### Test HTTP REST endpoints:
```bash
# Create a user
curl -X POST http://localhost:8000/api/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john@example.com"}'

# Get all users
curl http://localhost:8000/api/users

# Create a product
curl -X POST http://localhost:8000/api/products \
  -H "Content-Type: application/json" \
  -d '{"name": "Laptop", "price": 999.99, "description": "High-performance laptop"}'

# Create an order
curl -X POST http://localhost:8000/api/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "product_id": 1, "quantity": 2}'
```

### Test gRPC endpoints (via Gateway):
```bash
# Get all users via gRPC
curl http://localhost:8000/api/grpc/users

# Create user via gRPC
curl -X POST http://localhost:8000/api/grpc/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Jane Doe", "email": "jane@example.com"}'
```

## Troubleshooting

1. **Services not starting**: Check Docker logs
   ```bash
   docker-compose logs <service-name>
   ```

2. **Database connection errors**: Ensure database is healthy before services start (handled by `depends_on`)

3. **Proto compilation errors**: Ensure protoc and Go plugins are installed correctly

4. **gRPC connection errors**: Check that gRPC ports are accessible and services are running

## Technologies Used

- **Backend**: Go 1.21, Gin (HTTP framework), gRPC
- **Database**: PostgreSQL 15
- **Infrastructure**: Docker, Docker Compose
- **Communication**: HTTP REST APIs, gRPC (Protocol Buffers)

## Key Features

- **Dual Protocol Support**: Services can communicate via HTTP REST or gRPC
- **Fallback Mechanism**: Order Service falls back to HTTP if gRPC fails
- **Type Safety**: gRPC provides strong typing with Protocol Buffers
- **Performance**: gRPC offers better performance than JSON for inter-service communication
- **Service Isolation**: Each service has its own database

## License

This is a demonstration project for testing microservices architecture with Go.

