CREATE DATABASE IF NOT EXISTS pdf_design
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE pdf_design;

CREATE TABLE IF NOT EXISTS templates (
  id            VARCHAR(64)  NOT NULL PRIMARY KEY,
  name          VARCHAR(255) NOT NULL,
  page_size     VARCHAR(16)  NOT NULL DEFAULT 'A4',
  orientation   VARCHAR(16)  NOT NULL DEFAULT 'portrait',
  body_json     JSON         NOT NULL,
  created_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS data_sources (
  id            VARCHAR(64)  NOT NULL PRIMARY KEY,
  name          VARCHAR(255) NOT NULL,
  kind          VARCHAR(32)  NOT NULL COMMENT 'static_json | http_json | mysql_query',
  config_json   JSON         NOT NULL,
  created_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS tasks (
  id               VARCHAR(64)  NOT NULL PRIMARY KEY,
  name             VARCHAR(255) NOT NULL,
  template_id      VARCHAR(64)  NOT NULL,
  data_source_id   VARCHAR(64)  NULL,
  delivery_json    JSON         NOT NULL,
  cron_expr        VARCHAR(128) NOT NULL DEFAULT '',
  enabled          TINYINT(1)   NOT NULL DEFAULT 0,
  created_at       DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at       DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_tasks_template
    FOREIGN KEY (template_id) REFERENCES templates (id),
  CONSTRAINT fk_tasks_data_source
    FOREIGN KEY (data_source_id) REFERENCES data_sources (id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS task_runs (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  task_id       VARCHAR(64)     NOT NULL,
  status        VARCHAR(32)     NOT NULL COMMENT 'running | success | failed',
  error_message TEXT            NULL,
  started_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  finished_at   DATETIME(3)     NULL,
  CONSTRAINT fk_runs_task
    FOREIGN KEY (task_id) REFERENCES tasks (id)
) ENGINE=InnoDB;

CREATE INDEX idx_tasks_template ON tasks (template_id);
CREATE INDEX idx_runs_task_started ON task_runs (task_id, started_at DESC);
