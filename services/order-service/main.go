package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	productPb "order-service/proto/product"
	userPb "order-service/proto/user"
)

type Order struct {
	ID         int       `json:"id" db:"id"`
	UserID     int       `json:"user_id" db:"user_id"`
	ProductID  int       `json:"product_id" db:"product_id"`
	Quantity   int       `json:"quantity" db:"quantity"`
	TotalPrice float64   `json:"total_price" db:"total_price"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type OrderService struct {
	db             *sql.DB
	userClient     userPb.UserServiceClient
	productClient  productPb.ProductServiceClient
	userConn       *grpc.ClientConn
	productConn    *grpc.ClientConn
	userHTTPURL    string
	productHTTPURL string
}

func NewOrderService(db *sql.DB, userGRPCAddr, productGRPCAddr, userHTTPURL, productHTTPURL string) (*OrderService, error) {
	// Setup gRPC clients
	userConn, err := grpc.Dial(userGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to user service: %v", err)
	}

	productConn, err := grpc.Dial(productGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		userConn.Close()
		return nil, fmt.Errorf("failed to connect to product service: %v", err)
	}

	return &OrderService{
		db:             db,
		userClient:     userPb.NewUserServiceClient(userConn),
		productClient:  productPb.NewProductServiceClient(productConn),
		userConn:       userConn,
		productConn:    productConn,
		userHTTPURL:    userHTTPURL,
		productHTTPURL: productHTTPURL,
	}, nil
}

func (s *OrderService) Close() {
	if s.userConn != nil {
		s.userConn.Close()
	}
	if s.productConn != nil {
		s.productConn.Close()
	}
}

func (s *OrderService) validateUser(userID int32, useGRPC bool) bool {
	if useGRPC {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := s.userClient.GetUser(ctx, &userPb.GetUserRequest{UserId: userID})
		if err == nil {
			return true
		}
		log.Printf("gRPC error validating user: %v, falling back to HTTP", err)
	}

	// Fallback to HTTP
	resp, err := http.Get(fmt.Sprintf("%s/users/%d", s.userHTTPURL, userID))
	if err != nil {
		log.Printf("HTTP error validating user: %v", err)
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (s *OrderService) validateProduct(productID int32, useGRPC bool) (*productPb.ProductResponse, error) {
	if useGRPC {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		product, err := s.productClient.GetProduct(ctx, &productPb.GetProductRequest{ProductId: productID})
		if err == nil {
			return product, nil
		}
		log.Printf("gRPC error validating product: %v, falling back to HTTP", err)
	}

	// Fallback to HTTP
	resp, err := http.Get(fmt.Sprintf("%s/products/%d", s.productHTTPURL, productID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product not found")
	}

	var product struct {
		ID          int     `json:"id"`
		Name        string  `json:"name"`
		Price       float64 `json:"price"`
		Description string  `json:"description"`
		CreatedAt   string  `json:"created_at"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return nil, err
	}

	return &productPb.ProductResponse{
		Id:          int32(product.ID),
		Name:        product.Name,
		Price:       product.Price,
		Description: product.Description,
		CreatedAt:   product.CreatedAt,
	}, nil
}

func initDB(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL,
			total_price DECIMAL(10,2) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	return err
}

func setupHTTPServer(orderService *OrderService, port string) *http.Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		if err := orderService.db.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "order-service"})
	})

	r.GET("/orders", func(c *gin.Context) {
		rows, err := orderService.db.Query("SELECT id, user_id, product_id, quantity, total_price, created_at FROM orders ORDER BY id")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var orders []Order
		for rows.Next() {
			var order Order
			if err := rows.Scan(&order.ID, &order.UserID, &order.ProductID, &order.Quantity, &order.TotalPrice, &order.CreatedAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			orders = append(orders, order)
		}
		c.JSON(http.StatusOK, orders)
	})

	r.GET("/orders/:id", func(c *gin.Context) {
		var order Order
		err := orderService.db.QueryRow("SELECT id, user_id, product_id, quantity, total_price, created_at FROM orders WHERE id = $1", c.Param("id")).Scan(
			&order.ID, &order.UserID, &order.ProductID, &order.Quantity, &order.TotalPrice, &order.CreatedAt)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, order)
	})

	r.POST("/orders", func(c *gin.Context) {
		var req struct {
			UserID    int `json:"user_id"`
			ProductID int `json:"product_id"`
			Quantity  int `json:"quantity"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		if req.Quantity <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Quantity must be positive"})
			return
		}

		// Validate user exists (using gRPC with HTTP fallback)
		if !orderService.validateUser(int32(req.UserID), true) {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		// Validate product exists and get price (using gRPC with HTTP fallback)
		product, err := orderService.validateProduct(int32(req.ProductID), true)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		// Calculate total price
		totalPrice := product.Price * float64(req.Quantity)

		var order Order
		err = orderService.db.QueryRow(
			"INSERT INTO orders (user_id, product_id, quantity, total_price) VALUES ($1, $2, $3, $4) RETURNING id, user_id, product_id, quantity, total_price, created_at",
			req.UserID, req.ProductID, req.Quantity, totalPrice).Scan(
			&order.ID, &order.UserID, &order.ProductID, &order.Quantity, &order.TotalPrice, &order.CreatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, order)
	})

	return &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}
}

func main() {
	// Calling with 0 returns the current GOMAXPROCS value without changing it.
	currentProcs := runtime.GOMAXPROCS(0)

	// Print the current value
	fmt.Printf("Current GOMAXPROCS: %d\n", currentProcs)
	// You can also compare it to the total number of logical CPUs available:
	numCPU := runtime.NumCPU()
	fmt.Printf("Logical CPUs on machine: %d\n", numCPU)

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}
	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		dbPassword = "postgres"
	}
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "postgres-db"
	}
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "order_db"
	}

	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "5003"
	}

	userGRPCAddr := os.Getenv("USER_GRPC_HOST")
	if userGRPCAddr == "" {
		userGRPCAddr = "user-service:50051"
	} else {
		userGRPCAddr = userGRPCAddr + ":" + os.Getenv("USER_GRPC_PORT")
		if os.Getenv("USER_GRPC_PORT") == "" {
			userGRPCAddr = userGRPCAddr + ":50051"
		}
	}

	productGRPCAddr := os.Getenv("PRODUCT_GRPC_HOST")
	if productGRPCAddr == "" {
		productGRPCAddr = "product-service:50052"
	} else {
		productGRPCAddr = productGRPCAddr + ":" + os.Getenv("PRODUCT_GRPC_PORT")
		if os.Getenv("PRODUCT_GRPC_PORT") == "" {
			productGRPCAddr = productGRPCAddr + ":50052"
		}
	}

	userHTTPURL := os.Getenv("USER_SERVICE_URL")
	if userHTTPURL == "" {
		userHTTPURL = "http://user-service:5001"
	}

	productHTTPURL := os.Getenv("PRODUCT_SERVICE_URL")
	if productHTTPURL == "" {
		productHTTPURL = "http://product-service:5002"
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable", dbHost, dbUser, dbPassword, dbName)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	if err := initDB(db); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Create order service with gRPC clients
	orderService, err := NewOrderService(db, userGRPCAddr, productGRPCAddr, userHTTPURL, productHTTPURL)
	if err != nil {
		log.Fatalf("Failed to create order service: %v", err)
	}
	defer orderService.Close()

	// Setup HTTP server
	httpServer := setupHTTPServer(orderService, httpPort)

	// Start HTTP server
	go func() {
		log.Printf("HTTP server starting on port %s", httpPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	httpServer.Shutdown(ctx)
	log.Println("Server stopped")
}
