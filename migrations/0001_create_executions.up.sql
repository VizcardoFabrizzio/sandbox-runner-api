CREATE TABLE IF NOT EXISTS executions (
    id            CHAR(36)     NOT NULL PRIMARY KEY,
    language      VARCHAR(16)  NOT NULL,
    status        VARCHAR(16)  NOT NULL,
    exit_code     INT          NULL,
    duration_ms   BIGINT       NOT NULL,
    cpu_user_ms   BIGINT       NOT NULL DEFAULT 0,
    cpu_sys_ms    BIGINT       NOT NULL DEFAULT 0,
    max_rss_kb    BIGINT       NOT NULL DEFAULT 0,
    code_sha256   CHAR(64)     NOT NULL,
    truncated     BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    INDEX idx_executions_created_at (created_at),
    INDEX idx_executions_language (language),
    INDEX idx_executions_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
