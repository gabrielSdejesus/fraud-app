package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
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

type API struct {
	engine *RulesEngine
}

func NewAPI(engine *RulesEngine) *API {
	return &API{engine: engine}
}

// HandleTransfer godoc
// @Summary      Processar transferência bancária
// @Description  Recebe uma transferência, aplica regras de fraude (determinística + IA) e retorna o status.
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        request  body      TransferRequest  true  "Payload da transferência"
// @Success      200      {object}  TransferResponse
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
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
	}

	return c.JSON(http.StatusOK, TransferResponse{
		Status:     status,
		FraudScore: score,
		Message:    msg,
	})
}
