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
	prompt := fmt.Sprintf(`Analise esta transação bancária e retorne APENAS um JSON no formato {"score": 0.0 a 1.0, "justification": "string"}.
Conta: %d
Valor: R$ %.2f
Histórico: %s`, accountID, amount, history)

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

	// Tentar extrair o JSON da resposta da LLM
	var analysis FraudAnalysis
	if err := json.Unmarshal([]byte(ollamaResp.Response), &analysis); err != nil {
		return nil, fmt.Errorf("falha ao parsear resposta da IA: %s", ollamaResp.Response)
	}

	return &analysis, nil
}
