# Build stage
FROM golang:1.23-alpine AS builder

# Install protoc
RUN apk add --no-cache protobuf

# Install Go protoc plugins (using versions compatible with Go 1.23)
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.4.0

# Ensure Go bin is in PATH
ENV PATH=$PATH:/go/bin

WORKDIR /build

# Copy proto files
COPY proto /build/proto

# Copy go mod files first
COPY services/order-service/go.mod ./
RUN go mod download

# Generate proto code for both user and product (after go.mod is in place)
# Use M option to override go_package and module option for order-service
RUN protoc --go_out=. --go_opt=module=order-service \
    --go_opt=Mproto/user.proto=order-service/proto/user \
    --go_opt=Mproto/product.proto=order-service/proto/product \
    --go-grpc_out=. --go-grpc_opt=module=order-service \
    --go-grpc_opt=Mproto/user.proto=order-service/proto/user \
    --go-grpc_opt=Mproto/product.proto=order-service/proto/product \
    proto/user.proto proto/product.proto

# Copy source code
COPY services/order-service/main.go ./
COPY services/order-service/init_db.go ./

# Generate go.sum and build the applications
RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o order-service main.go && \
    CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o init_db init_db.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy the binaries from builder
COPY --from=builder /build/order-service .
COPY --from=builder /build/init_db .

EXPOSE 5003

CMD ["sh", "-c", "./init_db && ./order-service"]

