-- name: GetAccount :one
SELECT * FROM accounts WHERE id = $1 LIMIT 1;

-- name: ListAccounts :many
SELECT * FROM accounts ORDER BY id;

-- name: UpdateAccountBalance :exec
UPDATE accounts SET balance = balance + $2 WHERE id = $1;

-- name: CreateTransaction :one
INSERT INTO transactions (account_id, amount, status)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UpdateTransactionStatus :exec
UPDATE transactions SET status = $2 WHERE id = $1;

-- name: GetLastMinuteTransactions :many
SELECT * FROM transactions 
WHERE account_id = $1 
AND status = 'approved'
AND created_at >= NOW() - INTERVAL '1 minute';

-- name: CreateAuditLog :one
INSERT INTO audit_logs (transaction_id, raw_llm_response, fraud_score, token_usage_input, token_usage_output)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetAccountAudit :many
SELECT 
    t.id as transaction_id,
    t.amount,
    t.status,
    t.created_at as transaction_date,
    al.fraud_score,
    al.raw_llm_response
FROM transactions t
LEFT JOIN audit_logs al ON t.id = al.transaction_id
WHERE t.account_id = $1
ORDER BY t.created_at DESC;
