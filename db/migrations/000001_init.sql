CREATE TABLE accounts (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    balance DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    account_id INT REFERENCES accounts(id),
    amount DECIMAL(15, 2) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending', -- pending, approved, rejected, fraud
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE audit_logs (
    id SERIAL PRIMARY KEY,
    transaction_id INT REFERENCES transactions(id),
    raw_llm_response TEXT,
    fraud_score DECIMAL(3, 2),
    token_usage_input INT,
    token_usage_output INT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Dados iniciais para teste
INSERT INTO accounts (user_id, balance) VALUES ('user_1', 5000.00);
INSERT INTO accounts (user_id, balance) VALUES ('user_2', 100.00);
