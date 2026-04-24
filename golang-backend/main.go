package main

import (
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"

	_ "golang-backend/docs"

	"golang-backend/config"
	"golang-backend/internal/handler"
	"golang-backend/internal/model"
	"golang-backend/internal/repository"
	"golang-backend/internal/service"
	"golang-backend/router"
)

// @title           Golang Backend API
// @version         1.0
// @description     REST API สำหรับระบบ Authentication
// @host            localhost:8080
// @BasePath        /
func main() {
	cfg := config.Load()

	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	var db *gorm.DB
	var err error
	for i := 1; i <= 10; i++ {
		db, err = gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("รอ SQL Server... ลองครั้งที่ %d/10 (%v)", i, err)
		time.Sleep(5 * time.Second)
	}
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	log.Println("connected to SQL Server")

	db.AutoMigrate(&model.User{})
	log.Println("database migrated")

	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
	})
	log.Println("connected to Redis")

	accessExpiry, _ := time.ParseDuration(cfg.JWTAccessExpiry)
	refreshExpiry, _ := time.ParseDuration(cfg.JWTRefreshExpiry)

	userRepo    := repository.NewUserRepository(db)
	tokenStore  := repository.NewRedisTokenStore(redisClient)
	authService := service.NewAuthService(userRepo, tokenStore, cfg.JWTSecret, accessExpiry, refreshExpiry)
	authHandler := handler.NewAuthHandler(authService)

	r := router.Setup(authHandler, cfg.JWTSecret, cfg.AllowedOrigins)

	log.Printf("server running on port %s", cfg.AppPort)
	r.Run(":" + cfg.AppPort)
}
