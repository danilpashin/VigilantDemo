package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"vigilant/internal/auth"
	"vigilant/internal/database"
	"vigilant/internal/handler"
	"vigilant/internal/repository"
	"vigilant/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Printf("application error: %v", err)
		os.Exit(1)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}
	if err := configureGinMode(); err != nil {
		return err
	}

	handled, err := runMigrationCommand()
	if err != nil {
		return err
	}
	if handled {
		return nil
	}
	if err := auth.ValidateSigningKey(); err != nil {
		return fmt.Errorf("invalid JWT_KEY configuration: %w", err)
	}

	databaseURL, err := getDatabaseURL()
	if err != nil {
		return err
	}
	return runApp(databaseURL)
}

func getDatabaseURL() (string, error) {
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return "", fmt.Errorf("DATABASE_URL is not set")
	}
	return databaseURL, nil
}

func configureGinMode() error {
	mode := strings.TrimSpace(os.Getenv("GIN_MODE"))
	if mode == "" {
		mode = gin.DebugMode
	}

	switch mode {
	case gin.DebugMode, gin.ReleaseMode, gin.TestMode:
		gin.SetMode(mode)
		return nil
	default:
		return fmt.Errorf("invalid GIN_MODE %q; expected debug, release, or test", mode)
	}
}

func runApp(databaseURL string) error {
	db, err := database.Open(databaseURL)
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("close database: %v", err)
		}
	}()

	addr := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if addr == "" {
		addr = ":8080"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           newRouter(db),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return runServer(server)
}

func newRouter(db *gorm.DB) *gin.Engine {
	router := gin.New()
	postgresRepository := repository.NewRepository(db)
	auditLogService := service.NewAuditLogService(postgresRepository)
	router.Use(corsMiddleware(), gin.Logger(), auditLogMiddleware(auditLogService), gin.Recovery(), roleAccessMiddleware(postgresRepository))
	router.GET("/health", healthCheck(db))

	userService := service.NewUserService(postgresRepository)
	rulesetService := service.NewRulesetService(postgresRepository)
	dashboardService := service.NewDashboardService(postgresRepository)
	roleService := service.NewRoleService(postgresRepository)
	customerService := service.NewCustomerService(postgresRepository)
	cardService := service.NewCardService(postgresRepository)
	authorizationAttemptService := service.NewAuthorizationAttemptService(postgresRepository)

	userHandler := handler.NewUserHandler(userService)
	auditLogHandler := handler.NewAuditLogHandler(auditLogService)
	rulesetHandler := handler.NewRulesetHandler(rulesetService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)
	roleHandler := handler.NewRoleHandler(roleService)
	customerHandler := handler.NewCustomerHandler(customerService)
	cardHandler := handler.NewCardHandler(cardService)
	authorizationAttemptHandler := handler.NewAuthorizationAttemptHandler(authorizationAttemptService)

	router.POST("/users/authorize", userHandler.AuthorizeUser)
	router.GET("/profile", userHandler.GetProfile)
	router.PUT("/profile", userHandler.UpdateProfile)
	router.POST("/users", userHandler.CreateUser)
	router.GET("/users", userHandler.ListUsers)
	router.GET("/users/:id", userHandler.GetUser)
	router.PUT("/users/:id", userHandler.UpdateUser)
	router.DELETE("/users/:id", userHandler.DeleteUser)

	router.POST("/audit-logs", auditLogHandler.CreateAuditLog)
	router.GET("/audit-logs", auditLogHandler.ListAuditLogs)

	router.POST("/rulesets", rulesetHandler.CreateRuleset)
	router.GET("/rulesets", rulesetHandler.ListRulesets)
	router.POST("/antifraud/evaluate", rulesetHandler.Evaluate)
	router.GET("/dashboard/summary", dashboardHandler.GetSummary)

	router.GET("/roles", roleHandler.ListRoles)

	router.POST("/customers", customerHandler.CreateCustomer)
	router.GET("/customers", customerHandler.ListCustomers)
	router.GET("/customers/:id", customerHandler.GetCustomer)
	router.PUT("/customers/:id", customerHandler.UpdateCustomer)
	router.DELETE("/customers/:id", customerHandler.DeleteCustomer)

	router.POST("/cards", cardHandler.CreateCard)
	router.GET("/cards", cardHandler.ListCards)
	router.GET("/cards/:id", cardHandler.GetCard)
	router.PUT("/cards/:id", cardHandler.UpdateCard)
	router.DELETE("/cards/:id", cardHandler.DeleteCard)

	router.POST("/authorization-attempts", authorizationAttemptHandler.CreateAuthorizationAttempt)
	router.GET("/authorization-attempts", authorizationAttemptHandler.ListAuthorizationAttempts)

	return router
}

func corsMiddleware() gin.HandlerFunc {
	allowedOrigin := "http://localhost:3000"
	allowedMethods := "GET, POST, PUT, PATCH, DELETE, OPTIONS"
	allowedHeaders := "Origin, Content-Type, Accept, Authorization"

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == allowedOrigin {
			c.Header("Access-Control-Allow-Origin", allowedOrigin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
		}

		if c.Request.Method == http.MethodOptions {
			if origin == allowedOrigin {
				c.Header("Access-Control-Allow-Methods", allowedMethods)
				c.Header("Access-Control-Allow-Headers", allowedHeaders)
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func healthCheck(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := sqlDB.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}

func runServer(server *http.Server) error {
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("application listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		shutdownErr := gracefulShutdown(server)
		if shutdownErr != nil {
			_ = server.Close()
		}

		serveErr := <-serverErr
		if shutdownErr != nil {
			return shutdownErr
		}
		return serveErr
	}
}

func gracefulShutdown(server *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shut down HTTP server: %w", err)
	}
	log.Println("HTTP server shut down gracefully")
	return nil
}
