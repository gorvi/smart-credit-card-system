package main

import (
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
	"context"
)

var (
	db          *sql.DB
	rdb         *redis.Client
	serviceName = "card-service"
	version     = "0.1.0"
)

// Card 卡片模型
type Card struct {
	CardID         string    `json:"card_id"`
	CustomerID     string    `json:"customer_id"`
	ProductCode    string    `json:"product_code"`
	CardNumber     string    `json:"card_number"`
	CVV            string    `json:"-"` // 不序列化
	CardType       string    `json:"card_type"`
	CardLevel      string    `json:"card_level"`
	Status         string    `json:"status"`
	ExpireDate     string    `json:"expire_date"`
	OpenDate       *string   `json:"open_date,omitempty"`
	CloseDate      *string   `json:"close_date,omitempty"`
	PinRetryCount  int       `json:"pin_retry_count"`
	IsPinLocked    bool      `json:"is_pin_locked"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CardAccount 卡片账户模型
type CardAccount struct {
	AccountID         string  `json:"account_id"`
	CardID            string  `json:"card_id"`
	Currency          string  `json:"currency"`
	TotalLimit        float64 `json:"total_limit"`
	CashLimit         float64 `json:"cash_limit"`
	UsedLimit         float64 `json:"used_limit"`
	AvailableLimit    float64 `json:"available_limit"`
	TempLimit         float64 `json:"temp_limit"`
	TempLimitExpire   *string `json:"temp_limit_expire,omitempty"`
	MinPayment        float64 `json:"min_payment"`
	Status            string  `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// CreateCardRequest 创建卡片请求
type CreateCardRequest struct {
	CustomerID  string  `json:"customer_id" binding:"required"`
	ProductCode string  `json:"product_code" binding:"required"`
	CardLevel   string  `json:"card_level"` // STANDARD/GOLD/PLATINUM
	TotalLimit  float64 `json:"total_limit" binding:"required,min=1000"`
}

// ActivateCardRequest 激活卡片请求
type ActivateCardRequest struct {
	CVV string `json:"cvv" binding:"required,len=3"`
}

// UpdateLimitRequest 更新额度请求
type UpdateLimitRequest struct {
	TotalLimit float64 `json:"total_limit" binding:"required,min=1000"`
	Reason     string  `json:"reason"`
}

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func main() {
	gin.SetMode(gin.ReleaseMode)

	if err := initDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	if err := initRedis(); err != nil {
		log.Printf("Warning: Redis initialization failed: %v", err)
	}
	if rdb != nil {
		defer rdb.Close()
	}

	router := gin.Default()

	router.GET("/health", healthCheck)
	router.GET("/ready", readinessCheck)

	v1 := router.Group("/api/v1")
	{
		// 卡片管理
		v1.POST("/cards", createCard)
		v1.POST("/cards/:id/activate", activateCard)
		v1.GET("/cards/:id", getCard)
		v1.GET("/cards", listCards)
		v1.PUT("/cards/:id/status", updateCardStatus)

		// 额度管理
		v1.GET("/cards/:id/account", getCardAccount)
		v1.PUT("/cards/:id/limit", updateCardLimit)
		v1.POST("/cards/:id/temp-limit", setTempLimit)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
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

func initDB() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "root:root123@tcp(localhost:3306)/credit_card?charset=utf8mb4&parseTime=True&loc=Local"
	}

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connected successfully")
	return nil
}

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

func readinessCheck(c *gin.Context) {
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

// generateCardID 生成卡片ID
func generateCardID() string {
	return fmt.Sprintf("CARD%s%04d", time.Now().Format("20060102"), time.Now().Nanosecond()%10000)
}

// generateAccountID 生成账户ID
func generateAccountID() string {
	return fmt.Sprintf("ACCT%s%04d", time.Now().Format("20060102"), time.Now().Nanosecond()%10000)
}

// generateCardNumber 生成卡号（模拟）
func generateCardNumber() string {
	return fmt.Sprintf("6222%s%04d", time.Now().Format("20060102"), time.Now().Nanosecond()%10000)
}

// generateCVV 生成CVV（模拟）
func generateCVV() string {
	return fmt.Sprintf("%03d", time.Now().Nanosecond()%1000)
}

// createCard 申请卡片
func createCard(c *gin.Context) {
	var req CreateCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// 验证客户是否存在
	var customerExists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM customers WHERE customer_id = ?)", req.CustomerID).Scan(&customerExists)
	if err != nil || !customerExists {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Customer not found",
		})
		return
	}

	// 创建卡片
	cardID := generateCardID()
	cardNumber := generateCardNumber()
	cvv := generateCVV()
	expireDate := time.Now().AddDate(5, 0, 0).Format("2006-01-02")

	if req.CardLevel == "" {
		req.CardLevel = "STANDARD"
	}

	tx, err := db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to start transaction",
		})
		return
	}
	defer tx.Rollback()

	// 插入卡片
	_, err = tx.Exec(
		`INSERT INTO cards (card_id, customer_id, product_code, card_number, cvv, card_type, card_level, status, expire_date) 
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		cardID, req.CustomerID, req.ProductCode, cardNumber, cvv, "CREDIT", req.CardLevel, "PENDING", expireDate,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to create card: " + err.Error(),
		})
		return
	}

	// 创建账户
	accountID := generateAccountID()
	cashLimit := req.TotalLimit * 0.5 // 取现额度为总额度的50%

	_, err = tx.Exec(
		`INSERT INTO card_accounts (account_id, card_id, currency, total_limit, cash_limit, used_limit, available_limit, status) 
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		accountID, cardID, "CNY", req.TotalLimit, cashLimit, 0, req.TotalLimit, "ACTIVE",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to create account: " + err.Error(),
		})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to commit transaction",
		})
		return
	}

	c.JSON(http.StatusCreated, Response{
		Code:    201,
		Message: "Card created successfully",
		Data: gin.H{
			"card_id":     cardID,
			"card_number": maskCardNumber(cardNumber),
			"expire_date": expireDate,
			"status":      "PENDING",
			"cvv":         cvv, // 仅在创建时返回
		},
	})
}

// maskCardNumber 脱敏卡号
func maskCardNumber(cardNumber string) string {
	if len(cardNumber) < 8 {
		return cardNumber
	}
	return cardNumber[:4] + "****" + cardNumber[len(cardNumber)-4:]
}

// activateCard 激活卡片
func activateCard(c *gin.Context) {
	cardID := c.Param("id")

	var req ActivateCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// 验证CVV
	var storedCVV string
	err := db.QueryRow("SELECT cvv FROM cards WHERE card_id = ?", cardID).Scan(&storedCVV)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Card not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}

	if req.CVV != storedCVV {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Invalid CVV",
		})
		return
	}

	// 激活卡片
	openDate := time.Now().Format("2006-01-02")
	_, err = db.Exec(
		"UPDATE cards SET status = 'ACTIVE', open_date = ? WHERE card_id = ?",
		openDate, cardID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to activate card",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Card activated successfully",
		Data: gin.H{
			"card_id":    cardID,
			"status":     "ACTIVE",
			"open_date":  openDate,
		},
	})
}

// getCard 查询卡片
func getCard(c *gin.Context) {
	cardID := c.Param("id")

	var card Card
	err := db.QueryRow(
		`SELECT card_id, customer_id, product_code, card_number, card_type, card_level, status, 
		        expire_date, open_date, close_date, pin_retry_count, is_pin_locked, created_at, updated_at 
		 FROM cards WHERE card_id = ?`,
		cardID,
	).Scan(
		&card.CardID, &card.CustomerID, &card.ProductCode, &card.CardNumber, &card.CardType,
		&card.CardLevel, &card.Status, &card.ExpireDate, &card.OpenDate, &card.CloseDate,
		&card.PinRetryCount, &card.IsPinLocked, &card.CreatedAt, &card.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Card not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}

	// 脱敏卡号
	card.CardNumber = maskCardNumber(card.CardNumber)

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    card,
	})
}

// listCards 查询卡片列表
func listCards(c *gin.Context) {
	customerID := c.Query("customer_id")
	status := c.Query("status")
	page := 1
	size := 10

	fmt.Sscanf(c.DefaultQuery("page", "1"), "%d", &page)
	fmt.Sscanf(c.DefaultQuery("size", "10"), "%d", &size)

	whereClause := "WHERE 1=1"
	var args []interface{}{}

	if customerID != "" {
		whereClause += " AND customer_id = ?"
		args = append(args, customerID)
	}
	if status != "" {
		whereClause += " AND status = ?"
		args = append(args, status)
	}

	// 查询总数
	var total int
	err := db.QueryRow("SELECT COUNT(*) FROM cards "+whereClause, args...).Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}

	// 查询列表
	offset := (page - 1) * size
	query := `SELECT card_id, customer_id, product_code, card_number, card_type, card_level, status, 
			  expire_date, open_date, close_date, created_at 
			  FROM cards ` + whereClause + ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, size, offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}
	defer rows.Close()

	var cards []Card
	for rows.Next() {
		var card Card
		err := rows.Scan(
			&card.CardID, &card.CustomerID, &card.ProductCode, &card.CardNumber, &card.CardType,
			&card.CardLevel, &card.Status, &card.ExpireDate, &card.OpenDate, &card.CloseDate,
			&card.CreatedAt,
		)
		if err != nil {
			continue
		}
		card.CardNumber = maskCardNumber(card.CardNumber)
		cards = append(cards, card)
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data: gin.H{
			"list":  cards,
			"total": total,
			"page":  page,
			"size":  size,
			"pages": (total + size - 1) / size,
		},
	})
}

// updateCardStatus 更新卡片状态
func updateCardStatus(c *gin.Context) {
	cardID := c.Param("id")

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// 验证状态值
	validStatuses := map[string]bool{"ACTIVE": true, "FROZEN": true, "CLOSED": true}
	if !validStatuses[req.Status] {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid status",
		})
		return
	}

	var closeDate interface{}
	if req.Status == "CLOSED" {
		closeDate = time.Now().Format("2006-01-02")
	}

	_, err := db.Exec(
		"UPDATE cards SET status = ?, close_date = ? WHERE card_id = ?",
		req.Status, closeDate, cardID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to update card status",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Card status updated successfully",
		Data: gin.H{
			"card_id": cardID,
			"status":  req.Status,
		},
	})
}

// getCardAccount 查询卡片账户
func getCardAccount(c *gin.Context) {
	cardID := c.Param("id")

	var account CardAccount
	err := db.QueryRow(
		`SELECT account_id, card_id, currency, total_limit, cash_limit, used_limit, 
		        available_limit, temp_limit, temp_limit_expire, min_payment, status, created_at 
		 FROM card_accounts WHERE card_id = ?`,
		cardID,
	).Scan(
		&account.AccountID, &account.CardID, &account.Currency, &account.TotalLimit,
		&account.CashLimit, &account.UsedLimit, &account.AvailableLimit, &account.TempLimit,
		&account.TempLimitExpire, &account.MinPayment, &account.Status, &account.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Account not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    account,
	})
}

// updateCardLimit 更新卡片额度
func updateCardLimit(c *gin.Context) {
	cardID := c.Param("id")

	var req UpdateLimitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// 查询当前已用额度
	var usedLimit float64
	err := db.QueryRow("SELECT used_limit FROM card_accounts WHERE card_id = ?", cardID).Scan(&usedLimit)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: "Account not found",
		})
		return
	}

	// 计算新的可用额度
	availableLimit := req.TotalLimit - usedLimit
	cashLimit := req.TotalLimit * 0.5

	_, err = db.Exec(
		"UPDATE card_accounts SET total_limit = ?, cash_limit = ?, available_limit = ? WHERE card_id = ?",
		req.TotalLimit, cashLimit, availableLimit, cardID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to update limit",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Card limit updated successfully",
		Data: gin.H{
			"card_id":          cardID,
			"total_limit":      req.TotalLimit,
			"cash_limit":       cashLimit,
			"available_limit":  availableLimit,
			"used_limit":       usedLimit,
		},
	})
}

// setTempLimit 设置临时额度
func setTempLimit(c *gin.Context) {
	cardID := c.Param("id")

	var req struct {
		Amount float64 `json:"amount" binding:"required,min=0"`
		Days   int     `json:"days" binding:"required,min=1,max=90"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	expireDate := time.Now().AddDate(0, 0, req.Days).Format("2006-01-02")

	_, err := db.Exec(
		"UPDATE card_accounts SET temp_limit = ?, temp_limit_expire = ? WHERE card_id = ?",
		req.Amount, expireDate, cardID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to set temp limit",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Temp limit set successfully",
		Data: gin.H{
			"card_id":           cardID,
			"temp_limit":        req.Amount,
			"temp_limit_expire": expireDate,
		},
	})
}
