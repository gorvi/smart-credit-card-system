package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

var (
	db          *sql.DB
	rdb         *redis.Client
	serviceName = "customer-service"
	version     = "0.1.0"
)

// Customer 客户模型
type Customer struct {
	CustomerID   string    `json:"customer_id"`
	Name         string    `json:"name"`
	IDType       string    `json:"id_type"`
	IDNumber     string    `json:"id_number"`
	Mobile       string    `json:"mobile"`
	Email        string    `json:"email,omitempty"`
	Occupation   string    `json:"occupation,omitempty"`
	AnnualIncome float64   `json:"annual_income,omitempty"`
	RiskLevel    string    `json:"risk_level"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// CreateCustomerRequest 创建客户请求
type CreateCustomerRequest struct {
	Name         string  `json:"name" binding:"required"`
	IDType       string  `json:"id_type" binding:"required"`
	IDNumber     string  `json:"id_number" binding:"required"`
	Mobile       string  `json:"mobile" binding:"required"`
	Email        string  `json:"email"`
	Occupation   string  `json:"occupation"`
	AnnualIncome float64 `json:"annual_income"`
}

// UpdateCustomerRequest 更新客户请求
type UpdateCustomerRequest struct {
	Name         string  `json:"name"`
	Email        string  `json:"email"`
	Occupation   string  `json:"occupation"`
	AnnualIncome float64 `json:"annual_income"`
	Status       string  `json:"status"`
}

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func main() {
	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)

	// 初始化数据库
	if err := initDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// 初始化 Redis
	if err := initRedis(); err != nil {
		log.Printf("Warning: Redis initialization failed: %v", err)
	}
	if rdb != nil {
		defer rdb.Close()
	}

	router := gin.Default()

	// 健康检查
	router.GET("/health", healthCheck)
	router.GET("/ready", readinessCheck)

	// API v1 路由组
	v1 := router.Group("/api/v1")
	{
		// 客户相关接口
		v1.POST("/customers", createCustomer)
		v1.GET("/customers/:id", getCustomer)
		v1.PUT("/customers/:id", updateCustomer)
		v1.DELETE("/customers/:id", deleteCustomer)
		v1.GET("/customers", listCustomers)
	}

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	go func() {
		log.Printf("[%s v%s] Starting on port %s", serviceName, version, port)
		if err := router.Run(":" + port); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")
}

// initDB 初始化数据库连接
func initDB() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// 默认开发环境配置
		dsn = "root:root123@tcp(localhost:3306)/credit_card?charset=utf8mb4&parseTime=True&loc=Local"
	}

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// 设置连接池
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connected successfully")
	return nil
}

// initRedis 初始化Redis连接
func initRedis() error {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	rdb = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		rdb = nil
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Redis connected successfully")
	return nil
}

// healthCheck 健康检查
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data: gin.H{
			"service": serviceName,
			"version": version,
			"status":  "UP",
			"time":    time.Now().Format(time.RFC3339),
		},
	})
}

// readinessCheck 就绪检查
func readinessCheck(c *gin.Context) {
	// 检查数据库连接
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, Response{
			Code:    503,
			Message: "Database not ready",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    gin.H{"status": "READY"},
	})
}

// generateCustomerID 生成客户ID
func generateCustomerID() string {
	return fmt.Sprintf("CUST%s%04d", time.Now().Format("20060102"), time.Now().Nanosecond()%10000)
}

// createCustomer 创建客户
func createCustomer(c *gin.Context) {
	var req CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// 检查手机号是否已存在
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM customers WHERE mobile = ?)", req.Mobile).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, Response{
			Code:    409,
			Message: "Mobile number already registered",
		})
		return
	}

	// 创建客户
	customerID := generateCustomerID()
	_, err = db.Exec(
		`INSERT INTO customers (customer_id, name, id_type, id_number, mobile, email, occupation, annual_income, status) 
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		customerID, req.Name, req.IDType, req.IDNumber, req.Mobile, req.Email, req.Occupation, req.AnnualIncome, "ACTIVE",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to create customer: " + err.Error(),
		})
		return
	}

	// 查询创建后的客户信息
	customer, err := getCustomerByID(customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to retrieve customer",
		})
		return
	}

	// 清除缓存
	if rdb != nil {
		ctx := context.Background()
		rdb.Del(ctx, fmt.Sprintf("customer:%s", customerID))
	}

	c.JSON(http.StatusCreated, Response{
		Code:    201,
		Message: "Customer created successfully",
		Data:    customer,
	})
}

// getCustomer 获取客户信息
func getCustomer(c *gin.Context) {
	id := c.Param("id")

	// 先尝试从缓存获取
	if rdb != nil {
		ctx := context.Background()
		cached, err := rdb.Get(ctx, fmt.Sprintf("customer:%s", id)).Result()
		if err == nil && cached != "" {
			// 缓存命中
			log.Printf("Cache hit for customer %s", id)
		}
	}

	customer, err := getCustomerByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Customer not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}

	// 写入缓存
	if rdb != nil {
		ctx := context.Background()
		rdb.Set(ctx, fmt.Sprintf("customer:%s", id), customer.CustomerID, 5*time.Minute)
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    customer,
	})
}

// getCustomerByID 根据ID查询客户
func getCustomerByID(id string) (*Customer, error) {
	var customer Customer
	err := db.QueryRow(
		`SELECT customer_id, name, id_type, id_number, mobile, email, occupation, annual_income, risk_level, status, created_at, updated_at 
		 FROM customers WHERE customer_id = ?`,
		id,
	).Scan(
		&customer.CustomerID, &customer.Name, &customer.IDType, &customer.IDNumber,
		&customer.Mobile, &customer.Email, &customer.Occupation, &customer.AnnualIncome,
		&customer.RiskLevel, &customer.Status, &customer.CreatedAt, &customer.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// updateCustomer 更新客户信息
func updateCustomer(c *gin.Context) {
	id := c.Param("id")

	// 检查客户是否存在
	_, err := getCustomerByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Customer not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}

	var req UpdateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// 构建更新语句
	query := "UPDATE customers SET "
	var args []interface{}

	if req.Name != "" {
		query += "name = ?, "
		args = append(args, req.Name)
	}
	if req.Email != "" {
		query += "email = ?, "
		args = append(args, req.Email)
	}
	if req.Occupation != "" {
		query += "occupation = ?, "
		args = append(args, req.Occupation)
	}
	if req.AnnualIncome > 0 {
		query += "annual_income = ?, "
		args = append(args, req.AnnualIncome)
	}
	if req.Status != "" {
		query += "status = ?, "
		args = append(args, req.Status)
	}

	// 移除最后的逗号
	query = query[:len(query)-2]
	query += " WHERE customer_id = ?"
	args = append(args, id)

	_, err = db.Exec(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to update customer: " + err.Error(),
		})
		return
	}

	// 清除缓存
	if rdb != nil {
		ctx := context.Background()
		rdb.Del(ctx, fmt.Sprintf("customer:%s", id))
	}

	// 返回更新后的客户信息
	customer, _ := getCustomerByID(id)
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Customer updated successfully",
		Data:    customer,
	})
}

// deleteCustomer 删除客户（软删除）
func deleteCustomer(c *gin.Context) {
	id := c.Param("id")

	// 检查客户是否存在
	_, err := getCustomerByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Customer not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}

	// 软删除：更新状态为INACTIVE
	_, err = db.Exec("UPDATE customers SET status = 'INACTIVE' WHERE customer_id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to delete customer",
		})
		return
	}

	// 清除缓存
	if rdb != nil {
		ctx := context.Background()
		rdb.Del(ctx, fmt.Sprintf("customer:%s", id))
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Customer deleted successfully",
		Data:    gin.H{"customer_id": id},
	})
}

// ListCustomersRequest 查询客户列表请求
type ListCustomersRequest struct {
	Page     int    `form:"page" binding:"min=1"`
	Size     int    `form:"size" binding:"min=1,max=100"`
	Status   string `form:"status"`
	Mobile   string `form:"mobile"`
	Name     string `form:"name"`
}

// listCustomers 查询客户列表
func listCustomers(c *gin.Context) {
	var req ListCustomersRequest
	req.Page = 1
	req.Size = 10

	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid query parameters",
		})
		return
	}

	// 构建查询条件
	whereClause := "WHERE 1=1"
	var args []interface{}

	if req.Status != "" {
		whereClause += " AND status = ?"
		args = append(args, req.Status)
	}
	if req.Mobile != "" {
		whereClause += " AND mobile LIKE ?"
		args = append(args, "%"+req.Mobile+"%")
	}
	if req.Name != "" {
		whereClause += " AND name LIKE ?"
		args = append(args, "%"+req.Name+"%")
	}

	// 查询总数
	var total int
	countQuery := "SELECT COUNT(*) FROM customers " + whereClause
	err := db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}

	// 查询列表
	offset := (req.Page - 1) * req.Size
	query := `SELECT customer_id, name, id_type, id_number, mobile, email, occupation, annual_income, risk_level, status, created_at, updated_at 
			  FROM customers ` + whereClause + ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, req.Size, offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}
	defer rows.Close()

	var customers []Customer
	for rows.Next() {
		var customer Customer
		err := rows.Scan(
			&customer.CustomerID, &customer.Name, &customer.IDType, &customer.IDNumber,
			&customer.Mobile, &customer.Email, &customer.Occupation, &customer.AnnualIncome,
			&customer.RiskLevel, &customer.Status, &customer.CreatedAt, &customer.UpdatedAt,
		)
		if err != nil {
			continue
		}
		customers = append(customers, customer)
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data: gin.H{
			"list":     customers,
			"total":    total,
			"page":     req.Page,
			"size":     req.Size,
			"pages":    (total + req.Size - 1) / req.Size,
		},
	})
}
