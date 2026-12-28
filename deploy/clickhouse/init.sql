CREATE TABLE IF NOT EXISTS analytics.clicks (
    event_id   String,
    code       String,
    ts         DateTime,
    referrer   String,
    user_agent String,
    ip_hash    String
) ENGINE = ReplacingMergeTree
ORDER BY (code, ts, event_id);
