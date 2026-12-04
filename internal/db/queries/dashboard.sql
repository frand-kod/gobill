-- name: CountCustomers :one
SELECT COUNT(*) FROM customers;

-- name: CountCustomersBetween :one
SELECT COUNT(*) FROM customers WHERE created_at >= ? AND created_at < ?;

-- name: CountSubscriptionsByStatus :one
SELECT COUNT(*) FROM subscriptions WHERE status = ?;

-- name: CountExpiredBetween :one
SELECT COUNT(*) FROM subscriptions WHERE status = 'expired' AND expires_at >= ? AND expires_at < ?;

-- name: CountExpiredCustomers :one
SELECT COUNT(DISTINCT s.customer_id) FROM subscriptions s
WHERE s.status = 'expired'
  AND NOT EXISTS (SELECT 1 FROM subscriptions a WHERE a.customer_id = s.customer_id AND a.status = 'active');

-- name: CountActiveCustomers :one
SELECT COUNT(DISTINCT customer_id) FROM subscriptions WHERE status = 'active';
