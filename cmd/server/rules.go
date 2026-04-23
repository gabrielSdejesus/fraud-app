package main

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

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
	// 1. Buscar conta e validar saldo
	acc, err := e.queries.GetAccount(ctx, accountID)
	if err != nil {
		return "error", 0.0, fmt.Errorf("conta não encontrada")
	}

	balance, _ := strconv.ParseFloat(acc.Balance, 64)
	if balance < amount {
		return "insufficient_funds", 0.0, nil
	}

	status := "approved"
	score := 0.0

	// 2. Regras Determinísticas
	if amount > 10000 {
		status, score, _ = e.runHeuristic(ctx, acc, amount)
	} else {
		txs, err := e.queries.GetLastMinuteTransactions(ctx, sql.NullInt32{Int32: accountID, Valid: true})
		if err == nil && len(txs) >= 3 {
			status, score, _ = e.runHeuristic(ctx, acc, amount)
		}
	}

	// 3. Persistir Transação
	tx, err := e.queries.CreateTransaction(ctx, db.CreateTransactionParams{
		AccountID: sql.NullInt32{Int32: accountID, Valid: true},
		Amount:    fmt.Sprintf("%.2f", amount),
		Status:    status,
	})

	// 4. Se aprovada, descontar saldo
	if status == "approved" {
		_ = e.queries.UpdateAccountBalance(ctx, db.UpdateAccountBalanceParams{
			ID:      accountID,
			Balance: fmt.Sprintf("%.2f", -amount),
		})
	}

	// 5. Log de Auditoria se houve IA
	if score > 0 {
		_, _ = e.queries.CreateAuditLog(ctx, db.CreateAuditLogParams{
			TransactionID:  sql.NullInt32{Int32: tx.ID, Valid: true},
			FraudScore:      sql.NullString{String: fmt.Sprintf("%.2f", score), Valid: true},
			RawLlmResponse: sql.NullString{String: "Análise com contexto de saldo", Valid: true},
		})
	}

	return status, score, nil
}

func (e *RulesEngine) runHeuristic(ctx context.Context, acc db.Account, amount float64) (string, float64, error) {
	// Passando o saldo real para a IA julgar melhor
	history := fmt.Sprintf("Cliente possui saldo atual de R$ %s.", acc.Balance)
	analysis, err := e.advisor.Analyze(acc.ID, amount, history)
	if err != nil {
		return "approved", 0.1, nil
	}

	status := "approved"
	if analysis.Score > 0.7 {
		status = "fraud"
	}

	return status, analysis.Score, nil
}
