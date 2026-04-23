package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type FraudAdvisor struct {
	OllamaURL string
	Model     string
}

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type OllamaResponse struct {
	Response string `json:"response"`
}

type FraudAnalysis struct {
	Score         float64 `json:"score"`
	Justification string  `json:"justification"`
}

func NewFraudAdvisor(url string) *FraudAdvisor {
	return &FraudAdvisor{
		OllamaURL: url,
		Model:     "qwen2:1.5b",
	}
}

func (a *FraudAdvisor) Analyze(accountID int32, amount float64, history string) (*FraudAnalysis, error) {
	// Prompt Stuffing: Injetando regras de negócio e contexto diretamente no prompt
	systemPrompt := `Você é um Auditor de Risco em uma Fintech. Sua missão é identificar fraudes bancárias.
Analise a transação com base nos seguintes critérios de risco:
1. VALOR DISCREPANTE: Valores muito acima da média histórica são altamente suspeitos.
2. COMPORTAMENTO: Se o histórico indica estabilidade, mudanças bruscas aumentam o risco.
3. VALORES REDONDOS: Transações muito altas com valores exatos (ex: 20000.00) podem indicar teste de limite.

REGRAS DE RESPOSTA:
- Retorne um score de 0.0 (Seguro) a 1.0 (Fraude).
- Acima de 0.7 é considerado FRAUDE.
- Retorne APENAS um JSON puro no formato: {"score": 0.0, "justification": "explicação curta"}`

	prompt := fmt.Sprintf("%s\n\n### DADOS DA TRANSAÇÃO:\nConta: %d\nValor: R$ %.2f\nHistórico Recente: %s", 
		systemPrompt, accountID, amount, history)

	reqBody, _ := json.Marshal(OllamaRequest{
		Model:  a.Model,
		Prompt: prompt,
		Stream: false,
	})

	resp, err := http.Post(a.OllamaURL+"/api/generate", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, err
	}

	var analysis FraudAnalysis
	if err := json.Unmarshal([]byte(ollamaResp.Response), &analysis); err != nil {
		// Log para debug se a IA falhar no formato JSON
		fmt.Printf("DEBUG - Resposta bruta da IA: %s\n", ollamaResp.Response)
		return nil, fmt.Errorf("falha ao parsear resposta da IA")
	}

	return &analysis, nil
}
