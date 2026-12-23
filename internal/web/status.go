package web

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"net/http"
	"time"
)

type StatusPage struct {
	DB      *sql.DB
	Addr    string
	Started time.Time
}

type statusView struct {
	OK            bool
	Message       string
	Addr          string
	Uptime        string
	TemplateCount int
	TaskCount     int
	Templates     []item
	Tasks         []item
}

type item struct {
	ID   string
	Name string
}

func (s *StatusPage) Handler() http.Handler {
	tmpl := template.Must(template.New("status").Parse(statusHTML))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		view := statusView{
			OK:      true,
			Message: "MySQL 已连接，服务运行中",
			Addr:    s.Addr,
			Uptime:  time.Since(s.Started).Truncate(time.Second).String(),
		}
		if err := s.DB.Ping(); err != nil {
			view.OK = false
			view.Message = "MySQL ping 失败: " + err.Error()
		} else {
			_ = s.DB.QueryRow(`SELECT COUNT(*) FROM templates`).Scan(&view.TemplateCount)
			_ = s.DB.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&view.TaskCount)
			view.Templates = s.list(`SELECT id, name FROM templates ORDER BY updated_at DESC LIMIT 10`)
			view.Tasks = s.list(`SELECT id, name FROM tasks ORDER BY updated_at DESC LIMIT 10`)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = tmpl.Execute(w, view)
	})
}

func (s *StatusPage) HealthHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok := s.DB.Ping() == nil
		w.Header().Set("Content-Type", "application/json")
		if !ok {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":      ok,
			"mysql":   ok,
			"uptime":  time.Since(s.Started).String(),
			"service": "pdf-design",
		})
	})
}

func (s *StatusPage) list(q string) []item {
	rows, err := s.DB.Query(q)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.ID, &it.Name); err != nil {
			continue
		}
		out = append(out, it)
	}
	return out
}

const statusHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1"/>
<title>pdf-design · 控制台</title>
<style>
  :root {
    --bg: #f3efe6;
    --ink: #1c1914;
    --muted: #6b6458;
    --card: #fffdf8;
    --line: #d9d0c0;
    --ok: #1f6f4a;
    --bad: #9b2c2c;
    --accent: #0f4c5c;
  }
  * { box-sizing: border-box; }
  body {
    margin: 0;
    font-family: "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif;
    color: var(--ink);
    background:
      radial-gradient(900px 420px at 10% -10%, #e7f0ea 0%, transparent 60%),
      radial-gradient(700px 380px at 100% 0%, #efe6d6 0%, transparent 55%),
      var(--bg);
    min-height: 100vh;
  }
  .wrap { max-width: 960px; margin: 0 auto; padding: 40px 24px 64px; }
  .brand { font-size: 14px; letter-spacing: 0.12em; text-transform: uppercase; color: var(--accent); font-weight: 700; }
  h1 { margin: 8px 0 6px; font-size: 36px; line-height: 1.15; }
  .sub { color: var(--muted); margin: 0 0 28px; }
  .grid { display: grid; grid-template-columns: 1.2fr 1fr; gap: 16px; }
  @media (max-width: 800px) { .grid { grid-template-columns: 1fr; } }
  .card {
    background: var(--card);
    border: 1px solid var(--line);
    border-radius: 16px;
    padding: 20px 22px;
    box-shadow: 0 10px 30px rgba(28,25,20,0.04);
  }
  .pill {
    display: inline-flex; align-items: center; gap: 8px;
    padding: 6px 12px; border-radius: 999px; font-size: 13px; font-weight: 600;
  }
  .pill.ok { background: #e5f5ec; color: var(--ok); }
  .pill.bad { background: #fdecec; color: var(--bad); }
  .dot { width: 8px; height: 8px; border-radius: 50%; background: currentColor; }
  .meta { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-top: 18px; }
  .meta div { padding: 12px; border: 1px dashed var(--line); border-radius: 12px; }
  .meta .k { font-size: 12px; color: var(--muted); }
  .meta .v { font-size: 22px; font-weight: 700; margin-top: 4px; }
  h2 { font-size: 16px; margin: 0 0 12px; }
  ul { list-style: none; padding: 0; margin: 0; }
  li {
    display: flex; justify-content: space-between; gap: 12px; align-items: center;
    padding: 10px 0; border-bottom: 1px solid var(--line); font-size: 14px;
  }
  li:last-child { border-bottom: 0; }
  li a { color: var(--accent); font-weight: 600; text-decoration: none; }
  li a:hover { text-decoration: underline; }
  .id { color: var(--muted); font-family: ui-monospace, Consolas, monospace; font-size: 12px; }
  .actions { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 18px; }
  a.btn {
    text-decoration: none; color: white; background: var(--accent);
    padding: 10px 14px; border-radius: 10px; font-size: 14px; font-weight: 600;
  }
  a.btn.ghost { background: transparent; color: var(--accent); border: 1px solid var(--accent); }
  .note { margin-top: 16px; font-size: 13px; color: var(--muted); }
</style>
</head>
<body>
  <div class="wrap">
    <div class="brand">pdf-design</div>
    <h1>本地控制台</h1>
    <p class="sub">两个独立页面：PDF 设计器配版式与数据绑定；任务设计器关联模板并配置定时投递。</p>

    <div class="grid">
      <section class="card">
        {{if .OK}}
          <span class="pill ok"><span class="dot"></span>{{.Message}}</span>
        {{else}}
          <span class="pill bad"><span class="dot"></span>{{.Message}}</span>
        {{end}}
        <div class="meta">
          <div><div class="k">监听地址</div><div class="v">{{.Addr}}</div></div>
          <div><div class="k">已运行</div><div class="v">{{.Uptime}}</div></div>
          <div><div class="k">模板数</div><div class="v">{{.TemplateCount}}</div></div>
          <div><div class="k">任务数</div><div class="v">{{.TaskCount}}</div></div>
        </div>
        <div class="actions">
          <a class="btn" href="/designer?id=tpl_demo">PDF 设计器</a>
          <a class="btn" href="/tasks">任务设计器</a>
          <a class="btn ghost" href="/healthz">/healthz</a>
        </div>
        <p class="note">任务通过 templateId 关联模板；字段/图表 binding 只在 PDF 设计器里配置。</p>
      </section>

      <section class="card" id="templates">
        <h2>模板（对接任务设计器用 template_id）</h2>
        {{if .Templates}}
        <ul>
          {{range .Templates}}
          <li><a href="/designer?id={{.ID}}">{{.Name}}</a><span class="id">{{.ID}}</span></li>
          {{end}}
        </ul>
        {{else}}
        <p class="note">暂无模板</p>
        {{end}}

        <h2 style="margin-top:22px">任务</h2>
        {{if .Tasks}}
        <ul>
          {{range .Tasks}}
          <li><span>{{.Name}}</span><span class="id">{{.ID}}</span></li>
          {{end}}
        </ul>
        {{else}}
        <p class="note">暂无任务（任务设计器接入后在此显示）</p>
        {{end}}
      </section>
    </div>
  </div>
</body>
</html>
`
