# Fintech Fraud Audit Gateway 🚀

## 1. Objetivo do Projeto
Este microserviço foi desenvolvido para auditar transações bancárias em tempo real, utilizando uma abordagem híbrida que combina **regras determinísticas (heurísticas rápidas)** com **inteligência artificial generativa (LLM)** para detectar comportamentos suspeitos de fraude.

O foco é garantir segurança sem comprometer a performance, enviando para a IA apenas as transações que fogem do padrão de normalidade ou que possuem alto risco financeiro.

---

## 2. Princípio de Negócio e Validação de Fraude
A auditoria de fraude funciona em um fluxo de duas camadas:

### Camada 1: Regras Determinísticas (Hard Rules)
São verificações rápidas executadas diretamente no código e no banco de dados:
- **Limite de Valor:** Qualquer transação acima de **R$ 10.000,00** é automaticamente marcada para auditoria de IA.
- **Velocity (Velocidade):** Se uma conta realizar mais de **3 transações aprovadas em menos de 1 minuto**, o sistema identifica um comportamento atípico e aciona a IA.

### Camada 2: Análise Heurística via IA (Ollama)
Quando uma regra da Camada 1 é disparada, os dados são enviados para o `FraudAdvisor`.
- **Estratégia de IA:** Utilizamos **Prompt Stuffing** (em vez de RAG). Por ser um projeto de microserviço focado em uma transação específica, inserimos o contexto necessário (valor, histórico recente, dados do usuário) diretamente no prompt enviado à LLM. Isso simplifica a arquitetura, elimina a necessidade de um banco vetorial e fornece latência aceitável para o volume auditado.
- **Modelo:** Utilizamos o `qwen2:1.5b` via **Ollama**, rodando localmente em container.
- **Score:** A IA retorna um score de 0 a 1. Se o score for **> 0.7**, a transação é marcada como `fraud` e bloqueada.

---

## 3. Stack Tecnológica
- **Linguagem:** Go 1.24+ (Performance e concorrência)
- **Framework Web:** Echo v4 (Minimalista e rápido)
- **Banco de Dados:** PostgreSQL 16
- **IA/LLM:** Ollama (Modelo qwen2:1.5b)
- **Ferramentas de Desenvolvimento:**
  - `sqlc`: Geração de código Go a partir de SQL puro.
  - `golang-migrate`: Gestão de versionamento de banco de dados.
  - `Swagger`: Documentação interativa da API.
  - `Docker & Docker Compose`: Orquestração total da infraestrutura.

---

## 4. Fluxo de Funcionamento da Infraestrutura
A infraestrutura é 100% containerizada para garantir que o projeto rode em qualquer máquina sem dependências locais (exceto Docker).

1. **Docker Compose Up:** Sobe os containers de Banco (Postgres) e IA (Ollama).
2. **Ollama Provisioner:** Um container auxiliar detecta a saúde do Ollama e executa automaticamente o `ollama pull qwen2:1.5b`, garantindo que o modelo esteja disponível.
3. **App Container:** Compila e inicia o microserviço Go. Ele aguarda o banco e a IA estarem "Healthy" via Healthchecks do Docker antes de iniciar.
4. **Persistência:** Os dados do banco e os modelos da IA são persistidos na pasta `.docker/` na raiz do projeto, evitando downloads repetidos.

---

## 5. Configuração de Segurança e Ambiente
O projeto utiliza um arquivo `.env` para gerenciar variáveis sensíveis. **Nunca comite o arquivo `.env` no repositório.**

### Exemplo de Configuração (.env)
Crie um arquivo `.env` na raiz do projeto com os seguintes valores padrão para desenvolvimento local:
```env
# Banco de Dados
DB_URL=postgres://user:password@localhost:5432/fraud_db?sslmode=disable

# Ollama / IA
OLLAMA_URL=http://ollama:11434

# Servidor
SERVER_PORT=8085
```

### Segurança e Volumes
- **Volumes Docker:** As pastas em `.docker/` estão no `.gitignore`. Elas contêm dados persistentes do banco e os modelos da IA que não devem ser versionados.
- **Credenciais:** Em ambiente de produção, certifique-se de alterar o `user` e `password` do Postgres tanto no `.env` quanto no `docker-compose.yml`.

---

## 6. Como Executar e Testar

### Pré-requisitos
- Docker e Docker Compose instalados.

### Passo a Passo
1. Clone o repositório.
2. Execute o comando:
   ```bash
   docker-compose up -d --build
   ```
3. Aguarde alguns minutos (na primeira execução) para o download do modelo da IA.
4. **Documentação Swagger:** Acesse [http://localhost:8085/swagger/index.html](http://localhost:8085/swagger/index.html) para testar os endpoints.

### Endpoints Principais
- `POST /transfer`: Processa uma nova transação.
- `GET /health`: Verifica a saúde do sistema.

---

## 6. Exemplo de Payload (POST /transfer)
```json
{
  "account_id": 1,
  "amount": 15000.0,
  "merchant": "Ferrari Shop"
}
```
*Este payload disparará a regra de limite alto (> 10k) e invocará a IA para auditoria.*
