UPDATE rulesets
SET deactivated_at = now()
WHERE activated_at IS NOT NULL
  AND deactivated_at IS NULL;

INSERT INTO rulesets (
    version,
    content_checksum,
    config_snapshot,
    activated_at
)
SELECT
    COALESCE(MAX(version), 0) + 1,
    'sha256:4221620cd1f2a9ce7c613e174f15ef710a65808ce3787c0dc76ab664ddeb54e2',
    '{
        "amount_currency": "RUB",
        "review_score": 500,
        "block_score": 800,
        "review_amount_minor": 10000000,
        "block_amount_minor": 50000000,
        "card_velocity_limit": 5,
        "card_velocity_window_seconds": 600,
        "minimum_amount_history": 3,
        "unusual_amount_multiplier": 5,
        "high_risk_merchant_score": 300,
        "card_velocity_score": 350,
        "unusual_amount_score": 250,
        "cross_border_score": 200
    }'::jsonb,
    now()
FROM rulesets;
