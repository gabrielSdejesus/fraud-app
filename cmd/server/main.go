package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "fraud-tech/docs"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title           Fintech Fraud Audit Gateway API
// @version         1.0
// @description     Microserviço de auditoria de transações com IA (Ollama).
// @host            localhost:8085
// @BasePath        /

func main() {
	cfg := LoadConfig()
	fmt.Printf("Fraud Audit Gateway starting on port %s...\n", cfg.ServerPort)

	dbConn, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatalf("Erro ao abrir conexão com o banco: %v", err)
	}
	defer dbConn.Close()

	if err := dbConn.Ping(); err != nil {
		log.Fatalf("Erro ao conectar ao banco: %v", err)
	}
	fmt.Println("Database connection: OK")

	advisor := NewFraudAdvisor(cfg.OllamaURL)
	engine := NewRulesEngine(dbConn, advisor)

	api := NewAPI(engine)
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Rotas de conta
	e.GET("/accounts/:id", api.GetAccount)
	e.GET("/accounts/:id/audit", api.GetAudit)
	e.PATCH("/accounts/:id/deposit", api.Deposit)

	// Rota de transferência
	e.POST("/transfer", api.HandleTransfer)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	fmt.Printf("Servidor Echo rodando na porta %s...\n", cfg.ServerPort)
	if err := e.Start(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}
