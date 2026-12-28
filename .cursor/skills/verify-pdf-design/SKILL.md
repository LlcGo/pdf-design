---
name: verify-pdf-design
description: >-
  Verify the pdf-design web admin (Layui shell, PDF designer with Payload
  binding preview, scheduled tasks) by launching an isolated Go HTTP instance
  on :18080, driving the browser/API, and capturing proof artifacts. Use when
  proving a feature works end-to-end, after UI/API changes, or before claiming
  a designer/tasks/health regression is fixed.
---

# Verify pdf-design

Agent-facing recipe for proving user-visible behavior of **pdf-design**: a Go HTTP app with MySQL, admin shell at `/`, PDF designer at `/designer`, tasks at `/tasks`.

## Surface

| Surface | Role |
|---------|------|
| **Web UI (primary)** | Layui admin shell (`/`), iframe designer (`/#/designer` → `/designer?embed=1`), tasks (`/#/tasks` → `/tasks?embed=1`) |
| HTTP JSON API | `/api/templates`, `/api/tasks`, `/healthz` |
| CLI | none |

Drive the **web UI** for proofs; use HTTP for doctor side-checks and mutation confirmation.

## Launch

Isolated verify instance **only** on port **18080**. Never attach to the user's `:8080` session.

From repo root (`D:\LC\go\pdf-design` or checkout root):

```powershell
powershell -NoProfile -File .cursor/skills/verify-pdf-design/helpers/launch.ps1
```

Ready when stdout contains `VERIFY_LAUNCHED` and `healthz=ok`. Usable means:

- `GET http://127.0.0.1:18080/healthz` → `{"ok":true,"mysql":true,"service":"pdf-design"}`
- `GET http://127.0.0.1:18080/` returns the admin shell HTML

Preconditions the agent cannot invent:

- Local MySQL reachable with credentials from `config/config.yaml` (or example)
- Schema applied (`migrations/001_init.sql`, `migrations/002_seed_tasks.sql`) so `tpl_demo` / seed tasks exist

`launch.ps1` writes `config/config.verify.yaml` (gitignored) with `addr: ":18080"` from the local config, builds `bin/pdf-design.exe`, starts it, records PID in `.cursor/skills/verify-pdf-design/run/server.pid`.

If `:18080` is already taken by a foreign process, **refuse** (exit 2). Do not kill `:8080`.

## Doctor

```powershell
powershell -NoProfile -File .cursor/skills/verify-pdf-design/helpers/doctor.ps1
```

Require `DOCTOR_OK`. If anything looks wrong mid-run, re-run doctor before continuing. Failures include missing pid file, dead process, port owned by another PID, mysql false, or admin shell missing markers.

## Drive

**Harness:** Cursor IDE browser MCP (`cursor-ide-browser`: navigate, snapshot, click, fill, screenshot) plus `Invoke-WebRequest` / `Invoke-RestMethod` for API proof.

**Base URL:** `http://127.0.0.1:18080`

**Stable handles (prefer these):**

| Target | Handle |
|--------|--------|
| Admin shell | URL `/` or `/#/designer`, `/#/tasks`; sidebar links named `PDF 设计器`, `定时任务` |
| Designer (direct) | `/designer?embed=1&id=tpl_demo` (or `id=tpl_verify_*`) |
| Palette add text | button name containing `文本` |
| Palette add bar chart | button name containing `柱状图` |
| Apply payload | button `应用到画布` |
| Save template | button `保存到 MySQL` |
| Payload JSON | textbox / textarea `#payloadEdit` (accessible as the Payload panel editor) |
| Tasks page | `/tasks?embed=1`; buttons `新增任务`, `刷新` |
| Health | `GET /healthz` |

**Rules:**

- Never drive an instance you did not launch (no `:8080` unless doctor proves it is *this* run's pid — verify runs use `:18080` only).
- Prefer ARIA name / button text from snapshot over coordinates.
- Designer canvas is inside an iframe when opened via `/#/designer`; for reliable component clicks prefer **direct** `/designer?embed=1&id=...` unless proving the shell route itself.
- Mutating journeys use IDs prefixed `verify_` / `tpl_verify_` so seed `tpl_demo` is not the only mutation target when creating new rows.

Feature recipes live in [features/](./features/README.md).

## Evidence

Directory: `.cursor/skills/verify-pdf-design/artifacts/<feature-id>/`

Proof standards:

1. Exercise the real user path (UI click or documented URL), not only internal Go setters.
2. Capture **action + result** (e.g. snapshot before apply + after; screenshot of canvas showing bound text).
3. For saves, confirm side effect: `GET /api/templates/<id>` body contains expected fields / `previewPayload`.
4. UI proof: ARIA/snapshot YAML + PNG screenshot with app chrome or designer title visible.
5. API proof: request method/URL, status code, relevant JSON excerpt saved as `.json` or `.txt`.

Example layout after a run:

```text
artifacts/payload-preview/
  01-before-apply.png
  02-after-apply.png
  03-template-get.json
  notes.txt
```

## Cleanup

```powershell
powershell -NoProfile -File .cursor/skills/verify-pdf-design/helpers/cleanup.ps1
```

Stops **only** the PID in `run/server.pid` if it still owns `:18080`. Does **not** delete `artifacts/`. Optional fixture cleanup (delete `tpl_verify_*` via API) belongs in the feature Gotchas / end of drive — not in cleanup.ps1.

## Helpers

| Script | Purpose |
|--------|---------|
| `helpers/launch.ps1` | Build + start verify server on `:18080` |
| `helpers/doctor.ps1` | Read-only health / ownership check |
| `helpers/cleanup.ps1` | Kill verify PID; keep artifacts |

Always invoke with `powershell -NoProfile -File <path>` from repo root (or absolute path).

## Isolate

- HTTP: dedicated port **18080** (vs default **8080**).
- MySQL: same local `pdf_design` DB (app requires MySQL at startup). Prefer `verify_`-prefixed template/task IDs for writes.
- Two verify launches on the same machine: second must fail if `:18080` is busy — do not share one instance across agents.

## Stand-in gaps

If you proved on an already-migrated local MySQL instead of a fresh empty DB:

- Migrations / seed (`tpl_demo`, sample tasks) were assumed present — not re-verified by creating the database from zero in this skill run.
- Real target checklist: apply `migrations/*.sql`, ensure MySQL credentials match `config/config.yaml`, then `launch.ps1`.
