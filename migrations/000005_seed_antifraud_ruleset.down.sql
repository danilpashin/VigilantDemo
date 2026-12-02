DO $$
DECLARE
    seed_version integer;
BEGIN
    SELECT MIN(version)
      INTO seed_version
      FROM rulesets
     WHERE content_checksum = 'sha256:4221620cd1f2a9ce7c613e174f15ef710a65808ce3787c0dc76ab664ddeb54e2'
       AND config_snapshot->>'amount_currency' = 'RUB';

    IF seed_version IS NULL
       OR EXISTS (SELECT 1 FROM risk_decisions WHERE ruleset_version = seed_version) THEN
        RETURN;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM rulesets WHERE version > seed_version) THEN
        UPDATE rulesets
           SET activated_at = now(), deactivated_at = NULL
         WHERE version = (SELECT MAX(version) FROM rulesets WHERE version < seed_version);
    END IF;

    DELETE FROM rulesets
     WHERE version = seed_version
       AND content_checksum = 'sha256:4221620cd1f2a9ce7c613e174f15ef710a65808ce3787c0dc76ab664ddeb54e2';
END $$;
