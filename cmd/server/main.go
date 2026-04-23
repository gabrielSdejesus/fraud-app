package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "fraud-tech/docs" // Importar os docs gerados pelo swag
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

	// Conectar ao Banco de Dados
	dbConn, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatalf("Erro ao abrir conexão com o banco: %v", err)
	}
	defer dbConn.Close()

	if err := dbConn.Ping(); err != nil {
		log.Fatalf("Erro ao conectar ao banco: %v", err)
	}
	fmt.Println("Database connection: OK")

	// Inicializar Advisor e Engine
	advisor := NewFraudAdvisor(cfg.OllamaURL)
	engine := NewRulesEngine(dbConn, advisor)

	// Inicializar API Echo
	api := NewAPI(engine)
	e := echo.New()

	// Middlewares
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Rota do Swagger
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Rotas
	e.POST("/transfer", api.HandleTransfer)

	// Healthcheck
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	fmt.Printf("Servidor Echo rodando na porta %s...\n", cfg.ServerPort)
	if err := e.Start(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}
