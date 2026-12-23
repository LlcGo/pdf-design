USE pdf_design;

-- 确保演示模板存在
INSERT INTO templates (id, name, page_size, orientation, body_json)
VALUES ('tpl_demo', '演示周报', 'A4', 'portrait', '{"pageSize":"A4","pages":[{"components":[]}]}')
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 预制定时任务（默认未启用，可在后台改时间/启用）
INSERT INTO tasks (id, name, template_id, data_source_id, delivery_json, cron_expr, enabled)
VALUES
  ('task_weekly_report', '每周一销售周报', 'tpl_demo', NULL, '{"email":"me@example.com"}', '0 9 * * 1', 0),
  ('task_daily_summary', '每日摘要', 'tpl_demo', NULL, '{"email":"me@example.com"}', '0 18 * * *', 0),
  ('task_month_end', '月末报表', 'tpl_demo', NULL, '{"email":"me@example.com"}', '0 10 1 * *', 0)
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  cron_expr = VALUES(cron_expr),
  delivery_json = VALUES(delivery_json);
