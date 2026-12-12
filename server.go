package main

import (
	"log"
	"order-service/common"
	"order-service/handler"
	"order-service/middleware"
	"order-service/repository"
	"order-service/services"
	"order-service/utils"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Server struct {
	r    *gin.Engine
	IP   string
	PORT string
}

func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}
}

func NewServer() *Server {

	LoadConfig()

	mode := os.Getenv("PROJ_MODE")
	if mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	machine_id := os.Getenv("MACHINE_ID")
	if machine_id == "" {
		machine_id = "1"
	}
	mid, err := strconv.ParseInt(machine_id, 10, 64)
	if err != nil {
		log.Fatalf("无效的 MACHINE_ID: %s, 错误: %v", machine_id, err)
	}
	utils.SnowFlakeInit(mid)

	server := &Server{
		r:    gin.Default(),
		IP:   os.Getenv("IP"),
		PORT: os.Getenv("PORT"),
	}

	server.RegistRouters()

	return server
}

func (server *Server) StartListen() {
	ip := server.IP
	if ip == "" {
		ip = "0.0.0.0"
	}
	port := server.PORT
	if port == "" {
		port = "3000"
	}
	addr := ip + ":" + port
	log.Printf("%s🚀 服务器启动在 %s%s", common.ColorGreen, addr, common.ColorReset)

	err := server.r.Run(addr)
	if err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

func (server *Server) RegistRouters() {

	// 中间件注册
	// server.r.Use(middleware.HeaderMiddleware())
	server.r.Use(middleware.TimerMiddleware())

	// 依赖注入
	pg := repository.InitPgsql()
	orderRepo := repository.NewOrderRepository(pg)        // 2. 注入 db
	orderService := services.NewOrderService(orderRepo)   // 3. 注入 repo
	orderHandler := handler.NewOrderHandler(orderService) // 4. 注入 service
	if orderHandler != nil {
		// pending
	}
	_ = repository.InitMysql()

	orderGroupV1 := server.r.Group("/v1" /*, pre handle function */)
	{
		orderGroupV1.GET("/order", orderHandler.QueryOrderById)
		orderGroupV1.POST("/order", orderHandler.CreateOrder)
	}

	orderGroupNormal := server.r.Group("/")
	{
		orderGroupNormal.GET("/health", handler.GetHealth)
		orderGroupNormal.GET("/error", handler.GetError)
		orderGroupNormal.GET("/snow", handler.GetSnow)
	}

	server.r.NoRoute(handler.NoRoute)
}
