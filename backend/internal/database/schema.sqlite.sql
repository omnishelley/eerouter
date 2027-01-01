-- eeRouter lite schema (SQLite 3). Timestamps are stored as UTC text in the
-- modernc.org/sqlite "sqlite" time format (2006-01-02 15:04:05.999999999-07:00).

CREATE TABLE IF NOT EXISTS virtual_accounts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL COLLATE NOCASE UNIQUE,
  api_key TEXT NOT NULL UNIQUE,
  description TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS real_accounts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL COLLATE NOCASE UNIQUE,
  api_key TEXT NOT NULL,
  openai_base_url TEXT NOT NULL DEFAULT '',
  openai_enabled INTEGER NOT NULL DEFAULT 1,
  anthropic_base_url TEXT NOT NULL DEFAULT '',
  anthropic_enabled INTEGER NOT NULL DEFAULT 1,
  description TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS real_models (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  real_account_id INTEGER NOT NULL,
  model_id TEXT NOT NULL COLLATE NOCASE,
  context_window INTEGER NOT NULL DEFAULT 1000000,
  max_output_tokens INTEGER NOT NULL DEFAULT 128000,
  description TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  UNIQUE (real_account_id, model_id),
  FOREIGN KEY (real_account_id) REFERENCES real_accounts (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS virtual_models (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  virtual_account_id INTEGER NOT NULL,
  model_id TEXT NOT NULL COLLATE NOCASE,
  context_window INTEGER NOT NULL DEFAULT 1000000,
  max_output_tokens INTEGER NOT NULL DEFAULT 128000,
  routing_mode TEXT NOT NULL DEFAULT 'preset',
  routing_strategy TEXT NOT NULL DEFAULT 'priority',
  routing_rules TEXT NULL,
  rule_fallback INTEGER NOT NULL DEFAULT 1,
  description TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  UNIQUE (virtual_account_id, model_id),
  FOREIGN KEY (virtual_account_id) REFERENCES virtual_accounts (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS virtual_model_targets (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  virtual_model_id INTEGER NOT NULL,
  real_model_id INTEGER NOT NULL,
  priority INTEGER NOT NULL DEFAULT 100,
  weight INTEGER NOT NULL DEFAULT 1,
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  UNIQUE (virtual_model_id, real_model_id),
  FOREIGN KEY (virtual_model_id) REFERENCES virtual_models (id) ON DELETE CASCADE,
  FOREIGN KEY (real_model_id) REFERENCES real_models (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_vmt_real_model ON virtual_model_targets (real_model_id);
CREATE INDEX IF NOT EXISTS idx_vmt_vm_priority ON virtual_model_targets (virtual_model_id, priority);

CREATE TABLE IF NOT EXISTS usage_records (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  request_id TEXT NOT NULL,
  virtual_account_id INTEGER NOT NULL DEFAULT 0,
  virtual_account_name TEXT NOT NULL DEFAULT '',
  virtual_model_id INTEGER NOT NULL DEFAULT 0,
  virtual_model_name TEXT NOT NULL DEFAULT '',
  real_account_id INTEGER NOT NULL DEFAULT 0,
  real_account_name TEXT NOT NULL DEFAULT '',
  real_model_id INTEGER NOT NULL DEFAULT 0,
  real_model_name TEXT NOT NULL DEFAULT '',
  protocol TEXT NOT NULL DEFAULT '',
  success INTEGER NOT NULL DEFAULT 0,
  status_code INTEGER NOT NULL DEFAULT 0,
  prompt_tokens INTEGER NOT NULL DEFAULT 0,
  completion_tokens INTEGER NOT NULL DEFAULT 0,
  total_tokens INTEGER NOT NULL DEFAULT 0,
  latency_ms INTEGER NOT NULL DEFAULT 0,
  ttft_ms INTEGER NOT NULL DEFAULT 0,
  attempt_count INTEGER NOT NULL DEFAULT 0,
  error_message TEXT NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ur_created ON usage_records (created_at);
CREATE INDEX IF NOT EXISTS idx_ur_va_created ON usage_records (virtual_account_id, created_at);
CREATE INDEX IF NOT EXISTS idx_ur_vm_created ON usage_records (virtual_model_id, created_at);
CREATE INDEX IF NOT EXISTS idx_ur_ra_created ON usage_records (real_account_id, created_at);
CREATE INDEX IF NOT EXISTS idx_ur_rm_created ON usage_records (real_model_id, created_at);

CREATE TABLE IF NOT EXISTS settings (
  k TEXT NOT NULL PRIMARY KEY,
  v TEXT NOT NULL,
  updated_at DATETIME NOT NULL
);
