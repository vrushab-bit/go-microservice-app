package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	productPb "gateway-service/proto/product"
	userPb "gateway-service/proto/user"
)

type GatewayService struct {
	userClient     userPb.UserServiceClient
	productClient  productPb.ProductServiceClient
	userConn       *grpc.ClientConn
	productConn    *grpc.ClientConn
	userHTTPURL    string
	productHTTPURL string
	orderHTTPURL   string
}

func NewGatewayService(userGRPCAddr, productGRPCAddr, userHTTPURL, productHTTPURL, orderHTTPURL string) (*GatewayService, error) {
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

	return &GatewayService{
		userClient:     userPb.NewUserServiceClient(userConn),
		productClient:  productPb.NewProductServiceClient(productConn),
		userConn:       userConn,
		productConn:    productConn,
		userHTTPURL:    userHTTPURL,
		productHTTPURL: productHTTPURL,
		orderHTTPURL:   orderHTTPURL,
	}, nil
}

func (g *GatewayService) Close() {
	if g.userConn != nil {
		g.userConn.Close()
	}
	if g.productConn != nil {
		g.productConn.Close()
	}
}

func proxyRequest(url string, method string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{Timeout: 5 * time.Second}
	return client.Do(req)
}

func setupRouter(gateway *GatewayService) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// CORS middleware
	r.Use(cors.Default())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "gateway"})
	})

	// User Service HTTP endpoints
	r.GET("/api/users", func(c *gin.Context) {
		resp, err := proxyRequest(gateway.userHTTPURL+"/users", "GET", nil)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", body)
	})

	r.GET("/api/users/:id", func(c *gin.Context) {
		resp, err := proxyRequest(gateway.userHTTPURL+"/users/"+c.Param("id"), "GET", nil)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", body)
	})

	r.POST("/api/users", func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		resp, err := proxyRequest(gateway.userHTTPURL+"/users", "POST", bytes.NewReader(body))
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		respBody, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", respBody)
	})

	r.PUT("/api/users/:id", func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		resp, err := proxyRequest(gateway.userHTTPURL+"/users/"+c.Param("id"), "PUT", bytes.NewReader(body))
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		respBody, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", respBody)
	})

	r.DELETE("/api/users/:id", func(c *gin.Context) {
		resp, err := proxyRequest(gateway.userHTTPURL+"/users/"+c.Param("id"), "DELETE", nil)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", body)
	})

	// Product Service HTTP endpoints
	r.GET("/api/products", func(c *gin.Context) {
		resp, err := proxyRequest(gateway.productHTTPURL+"/products", "GET", nil)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", body)
	})

	r.GET("/api/products/:id", func(c *gin.Context) {
		resp, err := proxyRequest(gateway.productHTTPURL+"/products/"+c.Param("id"), "GET", nil)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", body)
	})

	r.POST("/api/products", func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		resp, err := proxyRequest(gateway.productHTTPURL+"/products", "POST", bytes.NewReader(body))
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		respBody, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", respBody)
	})

	r.PUT("/api/products/:id", func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		resp, err := proxyRequest(gateway.productHTTPURL+"/products/"+c.Param("id"), "PUT", bytes.NewReader(body))
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		respBody, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", respBody)
	})

	r.DELETE("/api/products/:id", func(c *gin.Context) {
		resp, err := proxyRequest(gateway.productHTTPURL+"/products/"+c.Param("id"), "DELETE", nil)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", body)
	})

	// Order Service HTTP endpoints
	r.GET("/api/orders", func(c *gin.Context) {
		resp, err := proxyRequest(gateway.orderHTTPURL+"/orders", "GET", nil)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", body)
	})

	r.GET("/api/orders/:id", func(c *gin.Context) {
		resp, err := proxyRequest(gateway.orderHTTPURL+"/orders/"+c.Param("id"), "GET", nil)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", body)
	})

	r.POST("/api/orders", func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		resp, err := proxyRequest(gateway.orderHTTPURL+"/orders", "POST", bytes.NewReader(body))
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		respBody, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "application/json", respBody)
	})

	// gRPC User endpoints
	r.GET("/api/grpc/users", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resp, err := gateway.userClient.GetUsers(ctx, &userPb.GetUsersRequest{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		users := make([]map[string]interface{}, len(resp.Users))
		for i, u := range resp.Users {
			users[i] = map[string]interface{}{
				"id":         u.Id,
				"name":       u.Name,
				"email":      u.Email,
				"created_at": u.CreatedAt,
			}
		}
		c.JSON(http.StatusOK, users)
	})

	r.GET("/api/grpc/users/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resp, err := gateway.userClient.GetUser(ctx, &userPb.GetUserRequest{UserId: int32(id)})
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		c.JSON(http.StatusOK, map[string]interface{}{
			"id":         resp.Id,
			"name":       resp.Name,
			"email":      resp.Email,
			"created_at": resp.CreatedAt,
		})
	})

	r.POST("/api/grpc/users", func(c *gin.Context) {
		var req struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resp, err := gateway.userClient.CreateUser(ctx, &userPb.CreateUserRequest{
			Name:  req.Name,
			Email: req.Email,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, map[string]interface{}{
			"id":         resp.Id,
			"name":       resp.Name,
			"email":      resp.Email,
			"created_at": resp.CreatedAt,
		})
	})

	// gRPC Product endpoints
	r.GET("/api/grpc/products", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resp, err := gateway.productClient.GetProducts(ctx, &productPb.GetProductsRequest{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		products := make([]map[string]interface{}, len(resp.Products))
		for i, p := range resp.Products {
			products[i] = map[string]interface{}{
				"id":          p.Id,
				"name":        p.Name,
				"price":       p.Price,
				"description": p.Description,
				"created_at":  p.CreatedAt,
			}
		}
		c.JSON(http.StatusOK, products)
	})

	r.GET("/api/grpc/products/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resp, err := gateway.productClient.GetProduct(ctx, &productPb.GetProductRequest{ProductId: int32(id)})
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		c.JSON(http.StatusOK, map[string]interface{}{
			"id":          resp.Id,
			"name":        resp.Name,
			"price":       resp.Price,
			"description": resp.Description,
			"created_at":  resp.CreatedAt,
		})
	})

	r.POST("/api/grpc/products", func(c *gin.Context) {
		var req struct {
			Name        string  `json:"name"`
			Price       float64 `json:"price"`
			Description string  `json:"description"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resp, err := gateway.productClient.CreateProduct(ctx, &productPb.CreateProductRequest{
			Name:        req.Name,
			Price:       req.Price,
			Description: req.Description,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, map[string]interface{}{
			"id":          resp.Id,
			"name":        resp.Name,
			"price":       resp.Price,
			"description": resp.Description,
			"created_at":  resp.CreatedAt,
		})
	})

	return r
}

func main() {
	// Calling with 0 returns the current GOMAXPROCS value without changing it.
	currentProcs := runtime.GOMAXPROCS(0)

	// Print the current value
	fmt.Printf("Current GOMAXPROCS: %d\n", currentProcs)
	// You can also compare it to the total number of logical CPUs available:
	numCPU := runtime.NumCPU()
	fmt.Printf("Logical CPUs on machine: %d\n", numCPU)

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	userGRPCAddr := os.Getenv("USER_GRPC_HOST")
	if userGRPCAddr == "" {
		userGRPCAddr = "user-service:50051"
	} else {
		portStr := os.Getenv("USER_GRPC_PORT")
		if portStr == "" {
			portStr = "50051"
		}
		userGRPCAddr = userGRPCAddr + ":" + portStr
	}

	productGRPCAddr := os.Getenv("PRODUCT_GRPC_HOST")
	if productGRPCAddr == "" {
		productGRPCAddr = "product-service:50052"
	} else {
		portStr := os.Getenv("PRODUCT_GRPC_PORT")
		if portStr == "" {
			portStr = "50052"
		}
		productGRPCAddr = productGRPCAddr + ":" + portStr
	}

	userHTTPURL := os.Getenv("USER_SERVICE_URL")
	if userHTTPURL == "" {
		userHTTPURL = "http://user-service:5001"
	}

	productHTTPURL := os.Getenv("PRODUCT_SERVICE_URL")
	if productHTTPURL == "" {
		productHTTPURL = "http://product-service:5002"
	}

	orderHTTPURL := os.Getenv("ORDER_SERVICE_URL")
	if orderHTTPURL == "" {
		orderHTTPURL = "http://order-service:5003"
	}

	gateway, err := NewGatewayService(userGRPCAddr, productGRPCAddr, userHTTPURL, productHTTPURL, orderHTTPURL)
	if err != nil {
		log.Fatalf("Failed to create gateway service: %v", err)
	}
	defer gateway.Close()

	router := setupRouter(gateway)
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		log.Printf("Gateway server starting on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server stopped")
}
