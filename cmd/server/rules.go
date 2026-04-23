package main

import (
	"context"
	"database/sql"
	"fmt"

	"fraud-tech/internal/infra/db"
	_ "github.com/lib/pq"
)

type RulesEngine struct {
	queries *db.Queries
	advisor *FraudAdvisor
}

func NewRulesEngine(database *sql.DB, advisor *FraudAdvisor) *RulesEngine {
	return &RulesEngine{
		queries: db.New(database),
		advisor: advisor,
	}
}

func (e *RulesEngine) AuditTransaction(ctx context.Context, accountID int32, amount float64) (string, float64, error) {
	status := "approved"
	score := 0.0

	// 1. Regra Determinística: Limite Alto (> 10.000)
	if amount > 10000 {
		fmt.Printf("Regra: Valor alto (R$ %.2f). Chamando IA...\n", amount)
		status, score, _ = e.runHeuristic(ctx, accountID, amount)
	} else {
		// 2. Regra Determinística: Velocity (> 3 txs/min)
		txs, err := e.queries.GetLastMinuteTransactions(ctx, sql.NullInt32{Int32: accountID, Valid: true})
		if err == nil && len(txs) >= 3 {
			fmt.Printf("Regra: Velocity detectado (%d txs/min). Chamando IA...\n", len(txs))
			status, score, _ = e.runHeuristic(ctx, accountID, amount)
		}
	}

	// Criar Transação no Banco
	tx, err := e.queries.CreateTransaction(ctx, db.CreateTransactionParams{
		AccountID: sql.NullInt32{Int32: accountID, Valid: true},
		Amount:    fmt.Sprintf("%.2f", amount),
		Status:    status,
	})
	if err != nil {
		return "error", 0.0, fmt.Errorf("erro ao salvar transação: %v", err)
	}

	// Se houve análise da IA, salvar o log de auditoria
	if score > 0 {
		_, _ = e.queries.CreateAuditLog(ctx, db.CreateAuditLogParams{
			TransactionID:  sql.NullInt32{Int32: tx.ID, Valid: true},
			FraudScore:      sql.NullString{String: fmt.Sprintf("%.2f", score), Valid: true},
			RawLlmResponse: sql.NullString{String: "Análise Heurística via Ollama", Valid: true},
		})
	}

	return status, score, nil
}

func (e *RulesEngine) runHeuristic(ctx context.Context, accountID int32, amount float64) (string, float64, error) {
	history := "Cliente com histórico estável."
	analysis, err := e.advisor.Analyze(accountID, amount, history)
	if err != nil {
		fmt.Printf("Erro na IA: %v. Aprovando por fallback.\n", err)
		return "approved", 0.1, nil // Fallback seguro
	}

	status := "approved"
	if analysis.Score > 0.7 {
		status = "fraud"
	}

	return status, analysis.Score, nil
}
