package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

// Customer 客户模型
type Customer struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	IDType      string    `json:"id_type"`
	IDNumber    string    `json:"id_number"`
	Mobile      string    `json:"mobile"`
	Email       string    `json:"email"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func main() {
	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)
	
	router := gin.Default()
	
	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "UP",
			"time":   time.Now().Format(time.RFC3339),
		})
	})
	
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
	
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8081"
		}
		log.Printf("Customer Service starting on port %s", port)
		if err := router.Run(":" + port); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()
	
	<-quit
	log.Println("Shutting down server...")
}

// createCustomer 创建客户
func createCustomer(c *gin.Context) {
	var customer Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "Invalid request body",
			"error":   err.Error(),
		})
		return
	}
	
	// TODO: 调用数据库保存
	customer.ID = "CUST" + time.Now().Format("20060102150405")
	customer.Status = "ACTIVE"
	customer.CreatedAt = time.Now()
	
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    customer,
	})
}

// getCustomer 获取客户信息
func getCustomer(c *gin.Context) {
	id := c.Param("id")
	
	// TODO: 从数据库查询
	customer := Customer{
		ID:        id,
		Name:      "张三",
		IDType:    "ID_CARD",
		IDNumber:  "310***********1234",
		Mobile:    "13800138000",
		Email:     "zhangsan@example.com",
		Status:    "ACTIVE",
		CreatedAt: time.Now(),
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    customer,
	})
}

// updateCustomer 更新客户信息
func updateCustomer(c *gin.Context) {
	id := c.Param("id")
	
	var customer Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "Invalid request body",
		})
		return
	}
	
	// TODO: 更新数据库
	customer.ID = id
	
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    customer,
	})
}

// deleteCustomer 删除客户
func deleteCustomer(c *gin.Context) {
	id := c.Param("id")
	
	// TODO: 软删除
	
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "Customer deleted successfully",
		"data":    gin.H{"id": id},
	})
}

// listCustomers 查询客户列表
func listCustomers(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	size := c.DefaultQuery("size", "10")
	
	// TODO: 分页查询
	customers := []Customer{
		{
			ID:        "CUST202403010001",
			Name:      "张三",
			Mobile:    "13800138000",
			Status:    "ACTIVE",
			CreatedAt: time.Now(),
		},
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"list":     customers,
			"page":     page,
			"size":     size,
			"total":    1,
		},
	})
}
