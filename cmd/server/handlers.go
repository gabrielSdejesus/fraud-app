package main

import (
	"database/sql"
	"net/http"
	"strconv"
	"fmt"

	"github.com/labstack/echo/v4"
	"fraud-tech/internal/infra/db"
)

type TransferRequest struct {
	AccountID int32   `json:"account_id" example:"1"`
	Amount    float64 `json:"amount" example:"500.0"`
	Merchant  string  `json:"merchant" example:"Amazon"`
}

type TransferResponse struct {
	Status     string  `json:"status" example:"approved"`
	FraudScore float64 `json:"fraud_score" example:"0.0"`
	Message    string  `json:"message" example:"Transação processada com sucesso"`
}

type DepositRequest struct {
	Amount float64 `json:"amount" example:"1000.0"`
}

type API struct {
	engine *RulesEngine
}

func NewAPI(engine *RulesEngine) *API {
	return &API{engine: engine}
}

// GetAccount godoc
// @Summary      Ver detalhes da conta
// @Tags         accounts
// @Param        id   path      int  true  "ID da Conta"
// @Success      200  {object}  map[string]interface{}
// @Router       /accounts/{id} [get]
func (api *API) GetAccount(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	acc, err := api.engine.queries.GetAccount(c.Request().Context(), int32(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "conta não encontrada"})
	}
	return c.JSON(http.StatusOK, acc)
}

// GetAudit godoc
// @Summary      Ver extrato e auditoria da conta
// @Tags         accounts
// @Param        id   path      int  true  "ID da Conta"
// @Success      200  {array}   map[string]interface{}
// @Router       /accounts/{id}/audit [get]
func (api *API) GetAudit(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	audit, err := api.engine.queries.GetAccountAudit(c.Request().Context(), sql.NullInt32{Int32: int32(id), Valid: true})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, audit)
}

// Deposit godoc
// @Summary      Depositar valor na conta
// @Tags         accounts
// @Param        id       path      int             true  "ID da Conta"
// @Param        request  body      DepositRequest  true  "Valor do depósito"
// @Success      200      {object}  map[string]string
// @Router       /accounts/{id}/deposit [patch]
func (api *API) Deposit(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var req DepositRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	err := api.engine.queries.UpdateAccountBalance(c.Request().Context(), db.UpdateAccountBalanceParams{
		ID:      int32(id),
		Balance: fmt.Sprintf("%.2f", req.Amount),
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "depósito realizado com sucesso"})
}

// HandleTransfer godoc
// @Summary      Processar transferência bancária
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        request  body      TransferRequest  true  "Payload da transferência"
// @Success      200      {object}  TransferResponse
// @Router       /transfer [post]
func (api *API) HandleTransfer(c echo.Context) error {
	var req TransferRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	status, score, err := api.engine.AuditTransaction(c.Request().Context(), req.AccountID, req.Amount)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	msg := "Transação processada com sucesso"
	if status == "fraud" {
		msg = "Transação bloqueada por suspeita de fraude"
	} else if status == "insufficient_funds" {
		msg = "Saldo insuficiente para realizar a transação"
	}

	return c.JSON(http.StatusOK, TransferResponse{
		Status:     status,
		FraudScore: score,
		Message:    msg,
	})
}
