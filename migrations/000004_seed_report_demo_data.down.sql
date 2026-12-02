-- Remove only seeded attempts that have no later risk-decision references.
DELETE FROM authorization_attempts AS attempts
WHERE attempts.id IN (
    '40000000-0000-4000-8000-000000000001',
    '40000000-0000-4000-8000-000000000002',
    '40000000-0000-4000-8000-000000000003',
    '40000000-0000-4000-8000-000000000004',
    '40000000-0000-4000-8000-000000000005',
    '40000000-0000-4000-8000-000000000006',
    '40000000-0000-4000-8000-000000000007',
    '40000000-0000-4000-8000-000000000008'
)
AND NOT EXISTS (
    SELECT 1 FROM risk_decisions
    WHERE risk_decisions.authorization_id = attempts.id
);

-- Keep fixture entities if other records have started using them.
DELETE FROM cards
WHERE id IN (
    '20000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000002',
    '20000000-0000-4000-8000-000000000003'
)
AND NOT EXISTS (
    SELECT 1 FROM authorization_attempts
    WHERE authorization_attempts.card_id = cards.id
);

DELETE FROM merchants
WHERE id IN (
    '30000000-0000-4000-8000-000000000001',
    '30000000-0000-4000-8000-000000000002',
    '30000000-0000-4000-8000-000000000003'
)
AND NOT EXISTS (
    SELECT 1 FROM authorization_attempts
    WHERE authorization_attempts.merchant_id = merchants.id
);

DELETE FROM customers
WHERE id IN (
    '10000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000002',
    '10000000-0000-4000-8000-000000000003'
)
AND NOT EXISTS (
    SELECT 1 FROM cards
    WHERE cards.customer_id = customers.id
)
AND NOT EXISTS (
    SELECT 1 FROM authorization_attempts
    WHERE authorization_attempts.customer_id = customers.id
);
