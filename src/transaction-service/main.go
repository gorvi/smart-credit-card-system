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
	serviceName = "transaction-service"
	version     = "0.1.0"
)

// Transaction 交易记录
type Transaction struct {
	TransactionID    string    `json:"transaction_id"`
	CardID           string    `json:"card_id"`
	AccountID        string    `json:"account_id"`
	TransactionType  string    `json:"transaction_type"`
	EntryType        string    `json:"entry_type"`
	Amount           float64   `json:"amount"`
	Currency         string    `json:"currency"`
	MerchantID       *string   `json:"merchant_id,omitempty"`
	MerchantName     *string   `json:"merchant_name,omitempty"`
	MerchantCategory *string   `json:"merchant_category,omitempty"`
	AuthCode         *string   `json:"auth_code,omitempty"`
	RiskScore        *float64  `json:"risk_score,omitempty"`
	RiskDecision     *string   `json:"risk_decision,omitempty"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

// AuthorizeRequest 交易授权请求
type AuthorizeRequest struct {
	CardID           string  `json:"card_id" binding:"required"`
	Amount           float64 `json:"amount" binding:"required,min=0.01"`
	Currency         string  `json:"currency" binding:"required"`
	MerchantID       string  `json:"merchant_id"`
	MerchantName     string  `json:"merchant_name"`
	MerchantCategory string  `json:"merchant_category"`
	DeviceID         string  `json:"device_id"`
	IPAddress        string  `json:"ip_address"`
}

// RepaymentRequest 还款请求
type RepaymentRequest struct {
	CardID         string  `json:"card_id" binding:"required"`
	Amount         float64 `json:"amount" binding:"required,min=0.01"`
	PaymentMethod  string  `json:"payment_method" binding:"required"`
	PaymentSource  string  `json:"payment_source"`
}

// Statement 账单
type Statement struct {
	StatementID     string    `json:"statement_id"`
	CardID          string    `json:"card_id"`
	AccountID       string    `json:"account_id"`
	StatementMonth  string    `json:"statement_month"`
	BillDate        string    `json:"bill_date"`
	DueDate         string    `json:"due_date"`
	OpeningBalance  float64   `json:"opening_balance"`
	NewCharges      float64   `json:"new_charges"`
	Payments        float64   `json:"payments"`
	ClosingBalance  float64   `json:"closing_balance"`
	MinPayment      float64   `json:"min_payment"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}

// Response 统一响应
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
		// 交易授权
		v1.POST("/transactions/authorize", authorizeTransaction)
		v1.GET("/transactions/:id", getTransaction)
		v1.GET("/cards/:id/transactions", listTransactions)

		// 账单
		v1.GET("/cards/:id/statements", listStatements)
		v1.GET("/statements/:id", getStatement)

		// 还款
		v1.POST("/repayments", createRepayment)
		v1.GET("/repayments/:id", getRepayment)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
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

// generateTransactionID 生成交易ID
func generateTransactionID() string {
	return fmt.Sprintf("TXN%s%04d", time.Now().Format("20060102"), time.Now().Nanosecond()%10000)
}

// generateAuthCode 生成授权码
func generateAuthCode() string {
	return fmt.Sprintf("%06d", time.Now().Nanosecond()%1000000)
}

// authorizeTransaction 交易授权（核心功能）
func authorizeTransaction(c *gin.Context) {
	var req AuthorizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// 1. 查询卡片和账户信息
	var cardStatus string
	var accountID string
	var availableLimit float64
	err := db.QueryRow(
		`SELECT c.status, a.account_id, a.available_limit 
		 FROM cards c 
		 JOIN card_accounts a ON c.card_id = a.card_id 
		 WHERE c.card_id = ? AND a.currency = ?`,
		req.CardID, req.Currency,
	).Scan(&cardStatus, &accountID, &availableLimit)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Card or account not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}

	// 2. 检查卡片状态
	if cardStatus != "ACTIVE" {
		c.JSON(http.StatusForbidden, Response{
			Code:    403,
			Message: "Card is not active: " + cardStatus,
		})
		return
	}

	// 3. 检查额度
	if req.Amount > availableLimit {
		c.JSON(http.StatusForbidden, Response{
			Code:    403,
			Message: "Insufficient credit limit",
			Data: gin.H{
				"requested_amount":  req.Amount,
				"available_limit": availableLimit,
			},
		})
		return
	}

	// 4. 风控检查（简化版）
	riskScore := calculateRiskScore(req)
	riskDecision := "APPROVE"
	if riskScore > 80 {
		riskDecision = "DECLINE"
	} else if riskScore > 50 {
		riskDecision = "CHALLENGE"
	}

	if riskDecision == "DECLINE" {
		c.JSON(http.StatusForbidden, Response{
			Code:    403,
			Message: "Transaction declined by risk control",
			Data: gin.H{
				"risk_score":    riskScore,
				"risk_decision": riskDecision,
			},
		})
		return
	}

	// 5. 创建交易记录
	transactionID := generateTransactionID()
	authCode := generateAuthCode()

	tx, err := db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to start transaction",
		})
		return
	}
	defer tx.Rollback()

	// 插入交易记录
	_, err = tx.Exec(
		`INSERT INTO transactions (transaction_id, card_id, account_id, transaction_type, entry_type, 
		 amount, currency, merchant_id, merchant_name, merchant_category, auth_code, 
		 risk_score, risk_decision, status) 
		 VALUES (?, ?, ?, 'PURCHASE', 'DEBIT', ?, ?, ?, ?, ?, ?, ?, ?, 'COMPLETED')`,
		transactionID, req.CardID, accountID, req.Amount, req.Currency,
		req.MerchantID, req.MerchantName, req.MerchantCategory,
		authCode, riskScore, riskDecision,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to create transaction: " + err.Error(),
		})
		return
	}

	// 更新额度（扣减可用额度）
	_, err = tx.Exec(
		"UPDATE card_accounts SET used_limit = used_limit + ?, available_limit = available_limit - ? WHERE account_id = ?",
		req.Amount, req.Amount, accountID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to update limit",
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

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Transaction authorized",
		Data: gin.H{
			"transaction_id": transactionID,
			"auth_code":      authCode,
			"amount":         req.Amount,
			"currency":       req.Currency,
			"status":         "COMPLETED",
			"risk_score":     riskScore,
			"risk_decision":  riskDecision,
		},
	})
}

// calculateRiskScore 计算风险评分（简化版）
func calculateRiskScore(req AuthorizeRequest) float64 {
	score := 10.0 // 基础分

	// 金额越大，风险越高
	if req.Amount > 10000 {
		score += 20
	}
	if req.Amount > 50000 {
		score += 30
	}

	// 境外交易风险较高
	if req.MerchantCategory == "OVERSEAS" {
		score += 15
	}

	return score
}

// getTransaction 查询交易详情
func getTransaction(c *gin.Context) {
	transactionID := c.Param("id")

	var txn Transaction
	err := db.QueryRow(
		`SELECT transaction_id, card_id, account_id, transaction_type, entry_type, amount, currency,
		        merchant_name, auth_code, risk_score, risk_decision, status, created_at 
		 FROM transactions WHERE transaction_id = ?`,
		transactionID,
	).Scan(
		&txn.TransactionID, &txn.CardID, &txn.AccountID, &txn.TransactionType, &txn.EntryType,
		&txn.Amount, &txn.Currency, &txn.MerchantName, &txn.AuthCode,
		&txn.RiskScore, &txn.RiskDecision, &txn.Status, &txn.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Transaction not found",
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
		Data:    txn,
	})
}

// listTransactions 查询交易列表
func listTransactions(c *gin.Context) {
	cardID := c.Param("id")
	page := 1
	size := 20

	fmt.Sscanf(c.DefaultQuery("page", "1"), "%d", &page)
	fmt.Sscanf(c.DefaultQuery("size", "20"), "%d", &size)

	var total int
	err := db.QueryRow("SELECT COUNT(*) FROM transactions WHERE card_id = ?", cardID).Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}

	offset := (page - 1) * size
	rows, err := db.Query(
		`SELECT transaction_id, transaction_type, amount, currency, merchant_name, status, created_at 
		 FROM transactions WHERE card_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		cardID, size, offset,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var txn Transaction
		rows.Scan(
			&txn.TransactionID, &txn.TransactionType, &txn.Amount, &txn.Currency,
			&txn.MerchantName, &txn.Status, &txn.CreatedAt,
		)
		transactions = append(transactions, txn)
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data: gin.H{
			"list":  transactions,
			"total": total,
			"page":  page,
			"size":  size,
		},
	})
}

// listStatements 查询账单列表
func listStatements(c *gin.Context) {
	cardID := c.Param("id")

	rows, err := db.Query(
		`SELECT statement_id, statement_month, bill_date, due_date, closing_balance, min_payment, status 
		 FROM statements WHERE card_id = ? ORDER BY statement_month DESC`,
		cardID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Database error",
		})
		return
	}
	defer rows.Close()

	var statements []Statement
	for rows.Next() {
		var stmt Statement
		rows.Scan(
			&stmt.StatementID, &stmt.StatementMonth, &stmt.BillDate, &stmt.DueDate,
			&stmt.ClosingBalance, &stmt.MinPayment, &stmt.Status,
		)
		statements = append(statements, stmt)
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    statements,
	})
}

// getStatement 查询账单详情
func getStatement(c *gin.Context) {
	statementID := c.Param("id")

	var stmt Statement
	err := db.QueryRow(
		`SELECT statement_id, card_id, statement_month, bill_date, due_date,
		        opening_balance, new_charges, payments, closing_balance, min_payment, status 
		 FROM statements WHERE statement_id = ?`,
		statementID,
	).Scan(
		&stmt.StatementID, &stmt.CardID, &stmt.StatementMonth, &stmt.BillDate, &stmt.DueDate,
		&stmt.OpeningBalance, &stmt.NewCharges, &stmt.Payments,
		&stmt.ClosingBalance, &stmt.MinPayment, &stmt.Status,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Statement not found",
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
		Data:    stmt,
	})
}

// createRepayment 创建还款
func createRepayment(c *gin.Context) {
	var req RepaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// 查询账户信息
	var accountID string
	var usedLimit float64
	err := db.QueryRow(
		"SELECT account_id, used_limit FROM card_accounts WHERE card_id = ?",
		req.CardID,
	).Scan(&accountID, &usedLimit)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: "Card account not found",
		})
		return
	}

	// 检查还款金额
	if req.Amount > usedLimit {
		req.Amount = usedLimit // 最多还已用额度
	}

	repaymentID := fmt.Sprintf("RPY%s%04d", time.Now().Format("20060102"), time.Now().Nanosecond()%10000)

	tx, err := db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to start transaction",
		})
		return
	}
	defer tx.Rollback()

	// 创建还款记录
	_, err = tx.Exec(
		`INSERT INTO repayments (repayment_id, card_id, repayment_type, amount, currency, payment_method, status) 
		 VALUES (?, ?, ?, ?, 'CNY', ?, 'SUCCESS')`,
		repaymentID, req.CardID, "PARTIAL", req.Amount, req.PaymentMethod,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to create repayment record",
		})
		return
	}

	// 恢复额度
	_, err = tx.Exec(
		"UPDATE card_accounts SET used_limit = used_limit - ?, available_limit = available_limit + ? WHERE account_id = ?",
		req.Amount, req.Amount, accountID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to update limit",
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

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Repayment successful",
		Data: gin.H{
			"repayment_id": repaymentID,
			"amount":       req.Amount,
			"status":       "SUCCESS",
		},
	})
}

// getRepayment 查询还款详情
func getRepayment(c *gin.Context) {
	repaymentID := c.Param("id")

	var repayment struct {
		RepaymentID    string    `json:"repayment_id"`
		CardID         string    `json:"card_id"`
		Amount         float64   `json:"amount"`
		PaymentMethod  string    `json:"payment_method"`
		Status         string    `json:"status"`
		CreatedAt      time.Time `json:"created_at"`
	}

	err := db.QueryRow(
		`SELECT repayment_id, card_id, amount, payment_method, status, created_at 
		 FROM repayments WHERE repayment_id = ?`,
		repaymentID,
	).Scan(
		&repayment.RepaymentID, &repayment.CardID, &repayment.Amount,
		&repayment.PaymentMethod, &repayment.Status, &repayment.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Repayment not found",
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
		Data:    repayment,
	})
}
