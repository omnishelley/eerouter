-- eeRouter schema (MySQL 8+, utf8mb4)

CREATE TABLE IF NOT EXISTS virtual_accounts (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name VARCHAR(120) NOT NULL,
  api_key VARCHAR(80) COLLATE utf8mb4_bin NOT NULL,
  description VARCHAR(500) NOT NULL DEFAULT '',
  enabled TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_va_name (name),
  UNIQUE KEY uk_va_api_key (api_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS real_accounts (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name VARCHAR(120) NOT NULL,
  api_key VARCHAR(1024) COLLATE utf8mb4_bin NOT NULL,
  openai_base_url VARCHAR(500) NOT NULL DEFAULT '',
  openai_enabled TINYINT(1) NOT NULL DEFAULT 1,
  anthropic_base_url VARCHAR(500) NOT NULL DEFAULT '',
  anthropic_enabled TINYINT(1) NOT NULL DEFAULT 1,
  description VARCHAR(500) NOT NULL DEFAULT '',
  enabled TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_ra_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS real_models (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  real_account_id BIGINT UNSIGNED NOT NULL,
  model_id VARCHAR(191) COLLATE utf8mb4_bin NOT NULL,
  context_window INT UNSIGNED NOT NULL DEFAULT 1000000,
  max_output_tokens INT UNSIGNED NOT NULL DEFAULT 128000,
  description VARCHAR(500) NOT NULL DEFAULT '',
  enabled TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_rm_account_model (real_account_id, model_id),
  CONSTRAINT fk_rm_account FOREIGN KEY (real_account_id) REFERENCES real_accounts (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS virtual_models (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  virtual_account_id BIGINT UNSIGNED NOT NULL,
  model_id VARCHAR(191) COLLATE utf8mb4_bin NOT NULL,
  context_window INT UNSIGNED NOT NULL DEFAULT 1000000,
  max_output_tokens INT UNSIGNED NOT NULL DEFAULT 128000,
  routing_mode VARCHAR(16) NOT NULL DEFAULT 'preset',
  routing_strategy VARCHAR(32) NOT NULL DEFAULT 'priority',
  routing_rules JSON NULL,
  rule_fallback TINYINT(1) NOT NULL DEFAULT 1,
  description VARCHAR(500) NOT NULL DEFAULT '',
  enabled TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_vm_account_model (virtual_account_id, model_id),
  CONSTRAINT fk_vm_account FOREIGN KEY (virtual_account_id) REFERENCES virtual_accounts (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS virtual_model_targets (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  virtual_model_id BIGINT UNSIGNED NOT NULL,
  real_model_id BIGINT UNSIGNED NOT NULL,
  `priority` INT NOT NULL DEFAULT 100,
  weight INT UNSIGNED NOT NULL DEFAULT 1,
  enabled TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_vmt_model_real (virtual_model_id, real_model_id),
  KEY idx_vmt_real_model (real_model_id),
  KEY idx_vmt_vm_priority (virtual_model_id, `priority`),
  CONSTRAINT fk_vmt_vm FOREIGN KEY (virtual_model_id) REFERENCES virtual_models (id) ON DELETE CASCADE,
  CONSTRAINT fk_vmt_real_model FOREIGN KEY (real_model_id) REFERENCES real_models (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS usage_records (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  request_id VARCHAR(64) NOT NULL,
  virtual_account_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  virtual_account_name VARCHAR(120) NOT NULL DEFAULT '',
  virtual_model_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  virtual_model_name VARCHAR(191) NOT NULL DEFAULT '',
  real_account_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  real_account_name VARCHAR(120) NOT NULL DEFAULT '',
  real_model_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  real_model_name VARCHAR(191) NOT NULL DEFAULT '',
  protocol VARCHAR(16) NOT NULL DEFAULT '',
  success TINYINT(1) NOT NULL DEFAULT 0,
  status_code INT NOT NULL DEFAULT 0,
  prompt_tokens INT UNSIGNED NOT NULL DEFAULT 0,
  completion_tokens INT UNSIGNED NOT NULL DEFAULT 0,
  total_tokens INT UNSIGNED NOT NULL DEFAULT 0,
  latency_ms INT UNSIGNED NOT NULL DEFAULT 0,
  ttft_ms INT UNSIGNED NOT NULL DEFAULT 0,
  attempt_count INT UNSIGNED NOT NULL DEFAULT 0,
  error_message VARCHAR(500) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL,
  PRIMARY KEY (id),
  KEY idx_ur_created (created_at),
  KEY idx_ur_va_created (virtual_account_id, created_at),
  KEY idx_ur_vm_created (virtual_model_id, created_at),
  KEY idx_ur_ra_created (real_account_id, created_at),
  KEY idx_ur_rm_created (real_model_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS cache_records (
  id CHAR(36) NOT NULL,
  request_id VARCHAR(64) NOT NULL,
  virtual_account_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  virtual_account_name VARCHAR(120) NOT NULL DEFAULT '',
  virtual_model_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  virtual_model_name VARCHAR(191) NOT NULL DEFAULT '',
  real_account_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  real_account_name VARCHAR(120) NOT NULL DEFAULT '',
  real_model_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  real_model_name VARCHAR(191) NOT NULL DEFAULT '',
  protocol VARCHAR(16) NOT NULL DEFAULT '',
  stream TINYINT(1) NOT NULL DEFAULT 0,
  status_code INT NOT NULL DEFAULT 0,
  success TINYINT(1) NOT NULL DEFAULT 0,
  prompt_tokens INT UNSIGNED NOT NULL DEFAULT 0,
  completion_tokens INT UNSIGNED NOT NULL DEFAULT 0,
  total_tokens INT UNSIGNED NOT NULL DEFAULT 0,
  latency_ms INT UNSIGNED NOT NULL DEFAULT 0,
  attempt_count INT UNSIGNED NOT NULL DEFAULT 0,
  request_body MEDIUMTEXT NULL,
  response_body MEDIUMTEXT NULL,
  request_truncated TINYINT(1) NOT NULL DEFAULT 0,
  response_truncated TINYINT(1) NOT NULL DEFAULT 0,
  error_message VARCHAR(500) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL,
  PRIMARY KEY (id),
  KEY idx_cr_created (created_at),
  KEY idx_cr_va_created (virtual_account_id, created_at),
  KEY idx_cr_vm_created (virtual_model_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS settings (
  k VARCHAR(100) NOT NULL,
  v TEXT NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  PRIMARY KEY (k)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
