CREATE TABLE IF NOT EXISTS player_profile (
  player_id BIGINT NOT NULL PRIMARY KEY,
  open_id VARCHAR(64) NOT NULL UNIQUE,
  nickname VARCHAR(64) NOT NULL,
  avatar_url VARCHAR(255) NOT NULL,
  status TINYINT NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS player_progression (
  player_id BIGINT NOT NULL PRIMARY KEY,
  level INT NOT NULL DEFAULT 1,
  exp BIGINT NOT NULL DEFAULT 0,
  unlocked_plot_count INT NOT NULL DEFAULT 6,
  daily_steal_limit INT NOT NULL DEFAULT 20,
  friend_limit INT NOT NULL DEFAULT 50,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS player_wallet (
  player_id BIGINT NOT NULL PRIMARY KEY,
  gold BIGINT NOT NULL DEFAULT 0,
  version BIGINT NOT NULL DEFAULT 0,
  updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS wallet_ledger (
  ledger_id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  player_id BIGINT NOT NULL,
  action VARCHAR(32) NOT NULL,
  request_id VARCHAR(64) NOT NULL,
  biz_ref_type VARCHAR(32) NOT NULL,
  biz_ref_id VARCHAR(64) NOT NULL,
  delta_gold BIGINT NOT NULL,
  balance_after BIGINT NOT NULL,
  created_at DATETIME NOT NULL,
  UNIQUE KEY uk_wallet_ledger (player_id, action, request_id),
  KEY idx_wallet_player_created (player_id, created_at)
);

CREATE TABLE IF NOT EXISTS player_item (
  player_id BIGINT NOT NULL,
  item_id VARCHAR(64) NOT NULL,
  quantity BIGINT NOT NULL DEFAULT 0,
  version BIGINT NOT NULL DEFAULT 0,
  updated_at DATETIME NOT NULL,
  PRIMARY KEY (player_id, item_id)
);

CREATE TABLE IF NOT EXISTS item_ledger (
  ledger_id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  player_id BIGINT NOT NULL,
  item_id VARCHAR(64) NOT NULL,
  action VARCHAR(32) NOT NULL,
  request_id VARCHAR(64) NOT NULL,
  delta_quantity BIGINT NOT NULL,
  balance_after BIGINT NOT NULL,
  biz_ref_type VARCHAR(32) NOT NULL,
  biz_ref_id VARCHAR(64) NOT NULL,
  created_at DATETIME NOT NULL,
  UNIQUE KEY uk_item_ledger (player_id, item_id, action, request_id)
);

CREATE TABLE IF NOT EXISTS farm_plot (
  player_id BIGINT NOT NULL,
  plot_index INT NOT NULL,
  plot_instance_id VARCHAR(64) NULL,
  crop_id VARCHAR(64) NULL,
  crop_config_version INT NULL,
  plot_state TINYINT NOT NULL DEFAULT 0,
  planted_at DATETIME NULL,
  mature_at DATETIME NULL,
  wither_at DATETIME NULL,
  base_yield INT NULL,
  remaining_yield INT NULL,
  harvest_gold_per_yield INT NULL,
  harvest_exp INT NULL,
  max_steal_count INT NULL,
  max_steal_ratio_bp INT NULL,
  steal_ratio_per_time_bp INT NULL,
  fertilizer_count INT NOT NULL DEFAULT 0,
  harvest_request_id VARCHAR(64) NULL,
  version BIGINT NOT NULL DEFAULT 0,
  updated_at DATETIME NOT NULL,
  PRIMARY KEY (player_id, plot_index),
  UNIQUE KEY uk_plot_instance (plot_instance_id)
);

CREATE TABLE IF NOT EXISTS plot_fertilizer_record (
  record_id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  player_id BIGINT NOT NULL,
  plot_index INT NOT NULL,
  plot_instance_id VARCHAR(64) NOT NULL,
  item_id VARCHAR(64) NOT NULL,
  request_id VARCHAR(64) NOT NULL,
  reduce_secs INT NOT NULL,
  created_at DATETIME NOT NULL,
  UNIQUE KEY uk_fertilizer_req (player_id, request_id),
  KEY idx_fertilizer_plot_instance (plot_instance_id),
  KEY idx_fertilizer_plot (player_id, plot_index)
);

CREATE TABLE IF NOT EXISTS plot_steal_record (
  steal_id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  owner_player_id BIGINT NOT NULL,
  plot_index INT NOT NULL,
  plot_instance_id VARCHAR(64) NOT NULL,
  thief_player_id BIGINT NOT NULL,
  action_date DATE NOT NULL,
  stolen_yield INT NOT NULL,
  request_id VARCHAR(64) NOT NULL,
  created_at DATETIME NOT NULL,
  UNIQUE KEY uk_steal_req (thief_player_id, request_id),
  UNIQUE KEY uk_steal_once_per_plot (plot_instance_id, thief_player_id),
  KEY idx_steal_plot_instance (plot_instance_id),
  KEY idx_plot_steal (owner_player_id, plot_index),
  KEY idx_thief_date (thief_player_id, action_date)
);

CREATE TABLE IF NOT EXISTS player_daily_counter (
  player_id BIGINT NOT NULL,
  action_date DATE NOT NULL,
  steal_total_count INT NOT NULL DEFAULT 0,
  updated_at DATETIME NOT NULL,
  PRIMARY KEY (player_id, action_date)
);

CREATE TABLE IF NOT EXISTS player_friend_daily_counter (
  player_id BIGINT NOT NULL,
  target_player_id BIGINT NOT NULL,
  action_date DATE NOT NULL,
  steal_count INT NOT NULL DEFAULT 0,
  updated_at DATETIME NOT NULL,
  PRIMARY KEY (player_id, target_player_id, action_date)
);

CREATE TABLE IF NOT EXISTS friend_edge (
  player_low_id BIGINT NOT NULL,
  player_high_id BIGINT NOT NULL,
  status TINYINT NOT NULL,
  requested_by BIGINT NOT NULL,
  created_at DATETIME NOT NULL,
  accepted_at DATETIME NULL,
  PRIMARY KEY (player_low_id, player_high_id)
);

CREATE TABLE IF NOT EXISTS player_mail (
  mail_id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  owner_player_id BIGINT NOT NULL,
  mail_type VARCHAR(32) NOT NULL,
  source_type VARCHAR(32) NULL,
  source_id VARCHAR(64) NULL,
  title VARCHAR(128) NOT NULL,
  content TEXT NOT NULL,
  sender_id VARCHAR(64) NOT NULL DEFAULT 'system',
  is_read TINYINT NOT NULL DEFAULT 0,
  is_claimed TINYINT NOT NULL DEFAULT 0,
  expire_at DATETIME NOT NULL,
  created_at DATETIME NOT NULL,
  UNIQUE KEY uk_mail_source (owner_player_id, source_type, source_id),
  KEY idx_mail_owner (owner_player_id, expire_at)
);

CREATE TABLE IF NOT EXISTS player_mail_attachment (
  mail_id BIGINT NOT NULL,
  item_type VARCHAR(16) NOT NULL,
  item_id VARCHAR(64) NOT NULL,
  quantity BIGINT NOT NULL,
  PRIMARY KEY (mail_id, item_type, item_id)
);

CREATE TABLE IF NOT EXISTS leaderboard_season (
  season_id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  season_type VARCHAR(32) NOT NULL,
  period_key VARCHAR(32) NOT NULL,
  start_at DATETIME NOT NULL,
  end_at DATETIME NOT NULL,
  status TINYINT NOT NULL,
  settled_at DATETIME NULL,
  UNIQUE KEY uk_season (season_type, period_key)
);

CREATE TABLE IF NOT EXISTS leaderboard_snapshot (
  snapshot_id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  season_id BIGINT NOT NULL,
  player_id BIGINT NOT NULL,
  rank_no INT NOT NULL,
  score BIGINT NOT NULL,
  created_at DATETIME NOT NULL,
  UNIQUE KEY uk_snapshot_player (season_id, player_id),
  UNIQUE KEY uk_snapshot_rank (season_id, rank_no),
  KEY idx_season_rank (season_id, rank_no)
);

CREATE TABLE IF NOT EXISTS season_reward (
  reward_id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  season_id BIGINT NOT NULL,
  player_id BIGINT NOT NULL,
  rank_no INT NOT NULL,
  mail_sent TINYINT NOT NULL DEFAULT 0,
  mail_id BIGINT NULL,
  physical_status VARCHAR(32) NULL,
  created_at DATETIME NOT NULL,
  UNIQUE KEY uk_season_player (season_id, player_id)
);

CREATE TABLE IF NOT EXISTS idempotency_request (
  player_id BIGINT NOT NULL,
  action VARCHAR(32) NOT NULL,
  request_id VARCHAR(64) NOT NULL,
  status TINYINT NOT NULL,
  response_body JSON NULL,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  PRIMARY KEY (player_id, action, request_id)
);

CREATE TABLE IF NOT EXISTS outbox_event (
  event_id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  aggregate_type VARCHAR(32) NOT NULL,
  aggregate_id VARCHAR(64) NOT NULL,
  event_type VARCHAR(64) NOT NULL,
  payload JSON NOT NULL,
  status TINYINT NOT NULL DEFAULT 0,
  available_at DATETIME NOT NULL,
  locked_by VARCHAR(64) NULL,
  locked_until DATETIME NULL,
  retry_count INT NOT NULL DEFAULT 0,
  last_error TEXT NULL,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  KEY idx_outbox_status (status, available_at),
  KEY idx_outbox_lock (locked_until)
);
