package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

// setupTestDB 创建测试数据库
func setupTestDB() (*sql.DB, error) {
	// 使用内存 SQLite
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		return nil, err
	}

	// 创建测试表
	schema := `
	CREATE TABLE customers (
		customer_id         TEXT PRIMARY KEY,
		name                TEXT NOT NULL,
		id_type             TEXT NOT NULL DEFAULT 'ID_CARD',
		id_number           TEXT NOT NULL,
		mobile              TEXT NOT NULL,
		email               TEXT,
		occupation          TEXT,
		annual_income       REAL,
		risk_level          TEXT DEFAULT 'NORMAL',
		status              TEXT DEFAULT 'ACTIVE',
		created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}

	return db, nil
}

// setupTestRouter 创建测试路由
func setupTestRouter() (*gin.Engine, *sql.DB) {
	gin.SetMode(gin.TestMode)

	db, err := setupTestDB()
	if err != nil {
		log.Fatal(err)
	}

	router := gin.New()

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, Response{
			Code:    200,
			Message: "success",
			Data:    gin.H{"status": "UP"},
		})
	})

	// 创建客户
	router.POST("/api/v1/customers", func(c *gin.Context) {
		var req CreateCustomerRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, Response{
				Code:    400,
				Message: "Invalid request: " + err.Error(),
			})
			return
		}

		customerID := fmt.Sprintf("CUST%s%04d", time.Now().Format("20060102"), time.Now().Nanosecond()%10000)

		_, err := db.Exec(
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

		var customer Customer
		db.QueryRow(
			`SELECT customer_id, name, id_type, id_number, mobile, email, occupation, annual_income, risk_level, status, created_at 
			 FROM customers WHERE customer_id = ?`, customerID,
		).Scan(
			&customer.CustomerID, &customer.Name, &customer.IDType, &customer.IDNumber,
			&customer.Mobile, &customer.Email, &customer.Occupation, &customer.AnnualIncome,
			&customer.RiskLevel, &customer.Status, &customer.CreatedAt,
		)

		c.JSON(http.StatusCreated, Response{
			Code:    201,
			Message: "Customer created successfully",
			Data:    customer,
		})
	})

	// 查询客户
	router.GET("/api/v1/customers/:id", func(c *gin.Context) {
		id := c.Param("id")

		var customer Customer
		err := db.QueryRow(
			`SELECT customer_id, name, id_type, id_number, mobile, email, occupation, annual_income, risk_level, status, created_at 
			 FROM customers WHERE customer_id = ?`, id,
		).Scan(
			&customer.CustomerID, &customer.Name, &customer.IDType, &customer.IDNumber,
			&customer.Mobile, &customer.Email, &customer.Occupation, &customer.AnnualIncome,
			&customer.RiskLevel, &customer.Status, &customer.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Customer not found",
			})
			return
		}

		c.JSON(http.StatusOK, Response{
			Code:    200,
			Message: "success",
			Data:    customer,
		})
	})

	// 查询列表
	router.GET("/api/v1/customers", func(c *gin.Context) {
		rows, err := db.Query(`SELECT customer_id, name, id_type, id_number, mobile, email, occupation, annual_income, risk_level, status, created_at FROM customers`)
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
			rows.Scan(
				&customer.CustomerID, &customer.Name, &customer.IDType, &customer.IDNumber,
				&customer.Mobile, &customer.Email, &customer.Occupation, &customer.AnnualIncome,
				&customer.RiskLevel, &customer.Status, &customer.CreatedAt,
			)
			customers = append(customers, customer)
		}

		c.JSON(http.StatusOK, Response{
			Code:    200,
			Message: "success",
			Data: gin.H{
				"list":  customers,
				"total": len(customers),
				"page":  1,
				"size":  len(customers),
			},
		})
	})

	return router, db
}

// TestHealthCheck 测试健康检查
func TestHealthCheck(t *testing.T) {
	router, db := setupTestRouter()
	defer db.Close()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	if !strings.Contains(w.Body.String(), `"status":"UP"`) {
		t.Errorf("Expected health status UP, got %s", w.Body.String())
	}

	log.Println("✅ 健康检查测试通过")
}

// TestCreateCustomer 测试创建客户
func TestCreateCustomer(t *testing.T) {
	router, db := setupTestRouter()
	defer db.Close()

	body := `{
		"name": "测试用户",
		"id_type": "ID_CARD",
		"id_number": "110101199001011234",
		"mobile": "13900139000",
		"email": "test@example.com",
		"occupation": "ENGINEER",
		"annual_income": 500000
	}`

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/customers", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	if !strings.Contains(w.Body.String(), `"code":201`) {
		t.Errorf("Expected code 201, got %s", w.Body.String())
	}

	if !strings.Contains(w.Body.String(), `"name":"测试用户"`) {
		t.Errorf("Expected customer name, got %s", w.Body.String())
	}

	log.Printf("✅ 创建客户测试通过，响应: %s", w.Body.String())
}

// TestGetCustomer 测试查询客户
func TestGetCustomer(t *testing.T) {
	router, db := setupTestRouter()
	defer db.Close()

	// 先创建客户
	body := `{"name":"张三","id_type":"ID_CARD","id_number":"110101199001011235","mobile":"13900139001"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/customers", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	// 提取 customer_id
	response := w.Body.String()
	var customerID string
	if idx := strings.Index(response, `"customer_id":"`); idx != -1 {
		start := idx + len(`"customer_id":"`)
		end := strings.Index(response[start:], `"`)
		if end != -1 {
			customerID = response[start : start+end]
		}
	}

	if customerID == "" {
		t.Fatal("Failed to extract customer ID")
	}

	// 查询客户
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/v1/customers/"+customerID, nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	if !strings.Contains(w.Body.String(), `"name":"张三"`) {
		t.Errorf("Expected customer name, got %s", w.Body.String())
	}

	log.Printf("✅ 查询客户测试通过，CustomerID: %s", customerID)
}

// TestListCustomers 测试查询列表
func TestListCustomers(t *testing.T) {
	router, db := setupTestRouter()
	defer db.Close()

	// 创建多个客户
	for i := 0; i < 3; i++ {
		body := fmt.Sprintf(`{"name":"用户%d","id_type":"ID_CARD","id_number":"1101011990010112%02d","mobile":"139001390%02d"}`, i, i+10, i+10)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/customers", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
	}

	// 查询列表
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/customers", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	if !strings.Contains(w.Body.String(), `"total":3`) {
		t.Errorf("Expected 3 customers, got %s", w.Body.String())
	}

	log.Printf("✅ 查询列表测试通过，共3条记录")
}

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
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
}
