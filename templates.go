package main

import (
	"html/template"
	"time"
)

type FacilityView struct {
	Facility
	RecordCount int64
}

type PageData struct {
	Error            string
	Notice           string
	Username         string
	CreatedKey       string
	CreatedLabel     string
	CreatedID        string
	CreatedName      string
	AdminKeyPrefix   string
	TotalClients     int64
	ActiveClients    int64
	TotalRecords     int64
	Facilities       []FacilityView
	ClientPage       int
	ClientLimit      int
	ClientTotal      int64
	ClientTotalPages int
	ClientQuery      string
	ClientStatus     string
	SelectedFac      *Facility
	Records          []SyncedRecord
	RecordPage       int
	RecordLimit      int
	RecordTotal      int64
	RecordTotalPages int
	RecordEntityType string
	EntityTypes      []string
	ServerOrigin     string
}

var funcMap = template.FuncMap{
	"fmtTime": func(t *time.Time) string {
		if t == nil || t.IsZero() {
			return "Never"
		}
		return t.Local().Format("2006-01-02 15:04")
	},
	"fmtTS": func(t time.Time) string {
		if t.IsZero() {
			return "—"
		}
		return t.Local().Format("2006-01-02 15:04")
	},
	"add": func(a, b int) int { return a + b },
	"sub": func(a, b int) int { return a - b },
}

var loginTmpl = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
  <title>PLS Sync Manager — Sign In</title>
  <style>
    :root {
      --bg: #0b1120;
      --surface: #111827;
      --border: #1f2937;
      --text: #f1f5f9;
      --muted: #94a3b8;
      --primary: #2563eb;
      --primary-hover: #1d4ed8;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      min-height: 100dvh;
      font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      background: radial-gradient(circle at 20% 0%, #1e3a8a33 0%, transparent 45%),
                  radial-gradient(circle at 80% 100%, #0ea5e922 0%, transparent 45%),
                  var(--bg);
      color: var(--text);
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 20px 16px;
    }
    .card {
      width: 100%;
      max-width: 420px;
      background: rgba(17, 24, 39, 0.94);
      border: 1px solid var(--border);
      border-radius: 18px;
      padding: 32px 26px;
      box-shadow: 0 28px 70px rgba(0, 0, 0, 0.5);
      backdrop-filter: blur(10px);
    }
    .brand { display: flex; align-items: center; gap: 12px; margin-bottom: 12px; }
    .mark {
      width: 42px; height: 42px; border-radius: 12px;
      background: linear-gradient(135deg, #2563eb, #0ea5e9);
      color: #fff; font-weight: 800; font-size: .95rem;
      display: flex; align-items: center; justify-content: center;
      box-shadow: 0 8px 20px rgba(37, 99, 235, 0.35);
      flex-shrink: 0;
    }
    h1 { margin: 0; font-size: 1.3rem; letter-spacing: -0.01em; }
    .sub { margin: 2px 0 0; color: var(--muted); font-size: .8rem; }
    p.desc { margin: 0 0 22px; color: var(--muted); font-size: .9rem; line-height: 1.45; }
    label { display: block; font-size: .8rem; font-weight: 600; margin-bottom: 6px; color: #cbd5e1; }
    input {
      width: 100%;
      min-height: 44px;
      padding: 10px 14px;
      border-radius: 10px;
      border: 1px solid #334155;
      background: #0b1120;
      color: #fff;
      font-size: .95rem;
      margin-bottom: 16px;
      transition: border-color .15s, box-shadow .15s;
    }
    input:focus { outline: none; border-color: #3b82f6; box-shadow: 0 0 0 3px rgba(59, 130, 246, .25); }
    button {
      width: 100%;
      min-height: 44px;
      padding: 11px 16px;
      border: 0;
      border-radius: 10px;
      background: linear-gradient(135deg, #2563eb, #1d4ed8);
      color: #fff;
      font-weight: 600;
      font-size: .95rem;
      cursor: pointer;
      transition: transform .08s, filter .15s;
    }
    button:hover { filter: brightness(1.08); }
    button:active { transform: translateY(1px); }
    .err {
      background: rgba(239, 68, 68, .14);
      border: 1px solid rgba(239, 68, 68, .4);
      color: #fecaca;
      padding: 11px 13px;
      border-radius: 10px;
      font-size: .86rem;
      margin-bottom: 16px;
    }
    .foot { margin-top: 18px; text-align: center; font-size: .78rem; color: #64748b; }
  </style>
</head>
<body>
  <div class="card">
    <div class="brand">
      <div class="mark">PS</div>
      <div>
        <h1>PLS Sync Manager</h1>
        <div class="sub">PrimeLabsys Multi-Tenant Hub</div>
      </div>
    </div>
    <p class="desc">Sign in with your Super Admin credentials to manage client organizations, Facility IDs, and API keys.</p>
    {{if .Error}}<div class="err" role="alert">{{.Error}}</div>{{end}}
    <form method="post" action="/login">
      <label for="username">Username</label>
      <input id="username" name="username" type="text" required placeholder="admin" autofocus autocomplete="username">
      <label for="password">Password</label>
      <input id="password" name="password" type="password" required placeholder="Enter password" autocomplete="current-password">
      <button type="submit">Sign In</button>
    </form>
    <div class="foot">Protected Super Admin Portal</div>
  </div>
</body>
</html>`))

var dashboardTmpl = template.Must(template.New("dashboard").Funcs(funcMap).Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
  <title>PLS Sync Manager — Super Admin</title>
  <style>
    :root {
      --bg: #f1f5f9;
      --surface: #ffffff;
      --surface-soft: #f8fafc;
      --border: #e2e8f0;
      --text: #0f172a;
      --muted: #64748b;
      --primary: #2563eb;
      --primary-hover: #1d4ed8;
      --success-bg: #ecfdf5;
      --success-bd: #6ee7b7;
      --success-tx: #065f46;
      --danger-tx: #b91c1c;
      --danger-bd: #fca5a5;
      --radius: 14px;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      background: var(--bg);
      color: var(--text);
      -webkit-font-smoothing: antialiased;
    }
    header {
      position: sticky;
      top: 0;
      z-index: 40;
      background: rgba(15, 23, 42, 0.96);
      backdrop-filter: blur(8px);
      color: #fff;
      padding: 12px 20px;
      border-bottom: 1px solid #1e293b;
    }
    .hdr-inner {
      max-width: 1200px;
      margin: 0 auto;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      flex-wrap: wrap;
    }
    .brand { display: flex; align-items: center; gap: 11px; min-width: 0; }
    .mark {
      width: 36px; height: 36px; border-radius: 10px;
      background: linear-gradient(135deg, #2563eb, #0ea5e9);
      color: #fff; font-weight: 800; font-size: .88rem;
      display: flex; align-items: center; justify-content: center;
      flex-shrink: 0;
    }
    header h1 { margin: 0; font-size: 1.05rem; letter-spacing: -0.01em; }
    header small { color: #94a3b8; font-size: .76rem; display: block; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 240px; }
    .hdr-right { display: flex; align-items: center; gap: 8px; }
    .user-pill {
      background: #1e293b;
      border: 1px solid #334155;
      color: #e2e8f0;
      padding: 6px 11px;
      border-radius: 999px;
      font-size: .78rem;
      display: inline-flex;
      align-items: center;
      gap: 6px;
    }
    .dot-online { width: 7px; height: 7px; border-radius: 999px; background: #22c55e; display: inline-block; }

    .container { max-width: 1200px; margin: 0 auto; padding: 20px 16px 56px; }
    .stats {
      display: grid;
      grid-template-columns: repeat(4, minmax(0, 1fr));
      gap: 12px;
      margin-bottom: 18px;
    }
    .stat {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      padding: 16px 18px;
      box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
    }
    .stat .label { font-size: .74rem; color: var(--muted); text-transform: uppercase; letter-spacing: .04em; font-weight: 600; }
    .stat .val { font-size: 1.6rem; font-weight: 700; margin-top: 6px; font-variant-numeric: tabular-nums; letter-spacing: -0.02em; }
    .stat .sub { font-size: .76rem; color: var(--muted); margin-top: 4px; overflow: hidden; text-overflow: ellipsis; }

    .panel {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      padding: 18px 20px;
      margin-bottom: 18px;
      box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
    }
    .panel-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      flex-wrap: wrap;
      margin-bottom: 14px;
    }
    .panel h2 { margin: 0; font-size: 1rem; font-weight: 700; letter-spacing: -0.01em; }
    .muted { color: var(--muted); font-size: .84rem; }

    .form-row { display: grid; grid-template-columns: 2fr 1fr auto; gap: 10px; align-items: end; }
    .pw-row { display: grid; grid-template-columns: 1fr 1fr auto; gap: 10px; align-items: end; }
    .grid-2 { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
    label { display: block; font-size: .78rem; font-weight: 600; color: #334155; margin-bottom: 5px; }
    input[type=text], input[type=password], input[type=search], select {
      width: 100%;
      min-height: 40px;
      padding: 8px 12px;
      border: 1px solid #cbd5e1;
      border-radius: 9px;
      font-size: .9rem;
      background: #fff;
      color: var(--text);
      transition: border-color .15s, box-shadow .15s;
    }
    input:focus, select:focus { outline: none; border-color: var(--primary); box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.14); }

    .btn {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 6px;
      min-height: 40px;
      padding: 8px 14px;
      border-radius: 9px;
      border: 1px solid transparent;
      font-size: .84rem;
      font-weight: 600;
      cursor: pointer;
      text-decoration: none;
      white-space: nowrap;
      transition: background .15s, border-color .15s, transform .06s;
    }
    .btn:active { transform: translateY(1px); }
    .btn-primary { background: var(--primary); color: #fff; }
    .btn-primary:hover { background: var(--primary-hover); }
    .btn-outline { background: #fff; border-color: #cbd5e1; color: var(--text); }
    .btn-outline:hover { background: var(--surface-soft); border-color: #94a3b8; }
    .btn-ghost-dark { background: #1e293b; border-color: #334155; color: #f8fafc; }
    .btn-ghost-dark:hover { background: #334155; }
    .btn-danger { background: #fff; border-color: var(--danger-bd); color: var(--danger-tx); }
    .btn-danger:hover { background: #fef2f2; }
    .btn-sm { min-height: 32px; padding: 5px 10px; font-size: .78rem; border-radius: 7px; }

    .alert {
      padding: 14px 16px;
      border-radius: var(--radius);
      margin-bottom: 18px;
      font-size: .88rem;
      line-height: 1.45;
    }
    .alert-ok { background: var(--success-bg); border: 1px solid var(--success-bd); color: var(--success-tx); }
    .alert-err { background: #fef2f2; border: 1px solid var(--danger-bd); color: #991b1b; }

    .setup-grid {
      display: grid;
      grid-template-columns: repeat(3, minmax(0, 1fr));
      gap: 10px;
      margin-top: 10px;
    }
    .setup-item {
      background: #0f172a;
      color: #e2e8f0;
      border-radius: 10px;
      padding: 10px 12px;
      display: flex;
      flex-direction: column;
      gap: 4px;
    }
    .setup-item small { color: #94a3b8; font-size: .72rem; text-transform: uppercase; letter-spacing: .04em; }
    .setup-val {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: .82rem;
      color: #38bdf8;
      word-break: break-all;
    }
    .copy-btn {
      background: #334155;
      color: #fff;
      border: 0;
      border-radius: 6px;
      padding: 4px 9px;
      font-size: .73rem;
      font-weight: 600;
      cursor: pointer;
      flex-shrink: 0;
    }
    .copy-btn:hover { background: #475569; }
    .copy-inline {
      background: #f1f5f9;
      border: 1px solid #cbd5e1;
      color: #334155;
      border-radius: 5px;
      padding: 2px 6px;
      font-size: .7rem;
      cursor: pointer;
      margin-left: 4px;
    }
    .copy-inline:hover { background: #e2e8f0; }

    .toolbar {
      display: flex;
      gap: 10px;
      flex-wrap: wrap;
      align-items: center;
      margin-bottom: 12px;
    }
    .toolbar input[type=search] { max-width: 300px; }
    .toolbar select { max-width: 160px; }

    table { width: 100%; border-collapse: collapse; font-size: .85rem; }
    th, td { text-align: left; padding: 11px 10px; border-bottom: 1px solid var(--border); vertical-align: middle; }
    th { font-size: .72rem; text-transform: uppercase; letter-spacing: .04em; color: var(--muted); background: var(--surface-soft); }
    tbody tr:hover { background: #f8fafc; }
    .badge { display: inline-flex; align-items: center; gap: 5px; padding: 3px 9px; border-radius: 999px; font-size: .73rem; font-weight: 600; }
    .badge-on { background: #dcfce7; color: #166534; }
    .badge-off { background: #e2e8f0; color: #475569; }
    .actions { display: flex; gap: 6px; flex-wrap: wrap; }
    code { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: .81rem; background: #f1f5f9; padding: 2px 6px; border-radius: 5px; }

    details.settings-box {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      margin-bottom: 18px;
      overflow: hidden;
    }
    details.settings-box summary {
      padding: 15px 20px;
      font-weight: 700;
      font-size: .95rem;
      cursor: pointer;
      list-style: none;
      display: flex;
      align-items: center;
      justify-content: space-between;
      background: var(--surface);
    }
    details.settings-box summary::-webkit-details-marker { display: none; }
    details.settings-box summary::after { content: "Show"; font-size: .76rem; font-weight: 600; color: var(--primary); }
    details.settings-box[open] summary::after { content: "Hide"; }
    details.settings-box .settings-body { padding: 4px 20px 20px; border-top: 1px solid var(--border); }

    .payload-pre {
      margin: 6px 0 0;
      padding: 8px 10px;
      background: #0f172a;
      color: #e2e8f0;
      border-radius: 7px;
      font-size: .75rem;
      overflow-x: auto;
      max-height: 180px;
    }

    .pagination {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      flex-wrap: wrap;
      margin-top: 14px;
      padding-top: 12px;
      border-top: 1px solid var(--border);
      font-size: .83rem;
      color: var(--muted);
    }
    .page-btns { display: flex; align-items: center; gap: 6px; }
    .btn.disabled { opacity: .45; pointer-events: none; }

    #toast {
      position: fixed;
      bottom: 18px;
      left: 50%;
      transform: translateX(-50%) translateY(20px);
      background: #0f172a;
      color: #fff;
      padding: 10px 16px;
      border-radius: 999px;
      font-size: .82rem;
      font-weight: 600;
      opacity: 0;
      pointer-events: none;
      transition: opacity .18s, transform .18s;
      z-index: 100;
      box-shadow: 0 12px 28px rgba(15, 23, 42, 0.35);
    }
    #toast.show { opacity: 1; transform: translateX(-50%) translateY(0); }

    /* Mobile responsive breakpoints */
    @media (max-width: 900px) {
      .stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
      .setup-grid { grid-template-columns: 1fr; }
      .grid-2 { grid-template-columns: 1fr; }
    }
    @media (max-width: 720px) {
      header { padding: 10px 14px; }
      header small { max-width: 170px; }
      .user-pill { display: none; }
      .container { padding: 14px 12px 48px; }
      .panel { padding: 15px 14px; }
      .form-row, .pw-row { grid-template-columns: 1fr; }
      .form-row .btn, .pw-row .btn { width: 100%; }
      .toolbar input[type=search], .toolbar select { max-width: none; width: 100%; }

      /* Turn tables into clean stacked cards on mobile */
      table.resp-table thead { display: none; }
      table.resp-table, table.resp-table tbody, table.resp-table tr, table.resp-table td {
        display: block;
        width: 100%;
      }
      table.resp-table tr {
        border: 1px solid var(--border);
        border-radius: 12px;
        padding: 12px;
        margin-bottom: 12px;
        background: #fff;
      }
      table.resp-table td {
        display: flex;
        justify-content: space-between;
        align-items: center;
        gap: 10px;
        border: 0;
        padding: 5px 0;
        text-align: right;
      }
      table.resp-table td::before {
        content: attr(data-label);
        font-size: .74rem;
        font-weight: 600;
        color: var(--muted);
        text-transform: uppercase;
        text-align: left;
        flex-shrink: 0;
      }
      table.resp-table td.actions-cell {
        flex-direction: column;
        align-items: stretch;
        padding-top: 10px;
        margin-top: 6px;
        border-top: 1px solid var(--border);
      }
      table.resp-table td.actions-cell::before { display: none; }
      table.resp-table .actions { width: 100%; }
      table.resp-table .actions > a,
      table.resp-table .actions > form { flex: 1 1 auto; }
      table.resp-table .actions button,
      table.resp-table .actions a { width: 100%; min-height: 36px; }
    }
  </style>
</head>
<body>
  <header>
    <div class="hdr-inner">
      <div class="brand">
        <div class="mark">PS</div>
        <div>
          <h1>PLS Sync Manager</h1>
          <small>{{.ServerOrigin}}</small>
        </div>
      </div>
      <div class="hdr-right">
        <span class="user-pill"><span class="dot-online"></span> {{.Username}} (Super Admin)</span>
        <form method="post" action="/logout" style="margin:0;">
          <button class="btn btn-ghost-dark btn-sm" type="submit">Log Out</button>
        </form>
      </div>
    </div>
  </header>

  <main class="container">
    {{if .Error}}<div class="alert alert-err" role="alert">{{.Error}}</div>{{end}}
    {{if .Notice}}<div class="alert alert-ok" role="status">{{.Notice}}</div>{{end}}

    {{if .CreatedKey}}
      <div class="alert alert-ok">
        <strong>Copy this {{if .CreatedLabel}}{{.CreatedLabel}}{{else}}API key{{end}} now — it will only be shown once.</strong>
        {{if .CreatedID}}
          <div style="margin-top:4px;font-size:.84rem;">Client: <strong>{{.CreatedName}}</strong></div>
          <div class="setup-grid">
            <div class="setup-item">
              <small>Server URL</small>
              <div class="setup-val">
                <span>{{.ServerOrigin}}</span>
                <button type="button" class="copy-btn" onclick="copyText('{{.ServerOrigin}}', this)">Copy</button>
              </div>
            </div>
            <div class="setup-item">
              <small>Facility ID</small>
              <div class="setup-val">
                <span>{{.CreatedID}}</span>
                <button type="button" class="copy-btn" onclick="copyText('{{.CreatedID}}', this)">Copy</button>
              </div>
            </div>
            <div class="setup-item">
              <small>API Key</small>
              <div class="setup-val">
                <span id="generated-secret">{{.CreatedKey}}</span>
                <button type="button" class="copy-btn" onclick="copyText(document.getElementById('generated-secret').textContent, this)">Copy</button>
              </div>
            </div>
          </div>
          <div style="margin-top:8px;font-size:.82rem;">Paste these three values into the client's <strong>pls-basic → Platform → Cloud Sync</strong> page and enable Hybrid Mode.</div>
        {{else}}
          <div class="setup-item" style="margin-top:10px;">
            <small>Admin API Key</small>
            <div class="setup-val">
              <span id="generated-secret">{{.CreatedKey}}</span>
              <button type="button" class="copy-btn" onclick="copyText(document.getElementById('generated-secret').textContent, this)">Copy</button>
            </div>
          </div>
        {{end}}
      </div>
    {{end}}

    <section class="stats" aria-label="Overview">
      <div class="stat">
        <div class="label">Total Clients</div>
        <div class="val">{{.TotalClients}}</div>
      </div>
      <div class="stat">
        <div class="label">Active Clients</div>
        <div class="val">{{.ActiveClients}}</div>
      </div>
      <div class="stat">
        <div class="label">Synced Records</div>
        <div class="val">{{.TotalRecords}}</div>
      </div>
      <div class="stat">
        <div class="label">Admin API Key</div>
        <div class="val" style="font-size:1rem;margin-top:10px;">
          {{if .AdminKeyPrefix}}<code>{{.AdminKeyPrefix}}</code>{{else}}<span class="muted">Not set</span>{{end}}
        </div>
        <div class="sub">{{if .AdminKeyPrefix}}Active bearer key{{else}}Generate below{{end}}</div>
      </div>
    </section>

    <section class="panel">
      <div class="panel-head">
        <h2>Onboard New Client Organization</h2>
        <span class="muted">Generates a unique Facility ID &amp; API key</span>
      </div>
      <form method="post" action="/clients">
        <div class="form-row">
          <div>
            <label for="name">Organization / Facility Name</label>
            <input id="name" name="name" type="text" required placeholder="e.g. Apex Clinicals & Medical Diagnostic Center">
          </div>
          <div>
            <label for="facilityId">Facility ID (optional)</label>
            <input id="facilityId" name="facilityId" type="text" placeholder="Auto-generated if blank">
          </div>
          <div>
            <button type="submit" class="btn btn-primary">+ Add Client</button>
          </div>
        </div>
      </form>
    </section>

    <section class="panel">
      <div class="panel-head">
        <h2>Registered Clients ({{.ClientTotal}})</h2>
        <span class="muted">Page {{.ClientPage}} of {{.ClientTotalPages}}</span>
      </div>
      <form method="get" action="/" class="toolbar">
        <input name="q" type="search" value="{{.ClientQuery}}" placeholder="Search by organization or Facility ID...">
        <select name="status">
          <option value="all" {{if eq .ClientStatus "all"}}selected{{end}}>All statuses</option>
          <option value="active" {{if eq .ClientStatus "active"}}selected{{end}}>Active only</option>
          <option value="inactive" {{if eq .ClientStatus "inactive"}}selected{{end}}>Inactive only</option>
        </select>
        <select name="limit" style="max-width:120px;">
          <option value="10" {{if eq .ClientLimit 10}}selected{{end}}>10 / page</option>
          <option value="20" {{if eq .ClientLimit 20}}selected{{end}}>20 / page</option>
          <option value="50" {{if eq .ClientLimit 50}}selected{{end}}>50 / page</option>
        </select>
        <button type="submit" class="btn btn-outline btn-sm">Apply</button>
        {{if or .ClientQuery (ne .ClientStatus "all")}}
          <a href="/" class="btn btn-outline btn-sm">Reset</a>
        {{end}}
      </form>
      <div style="overflow-x:auto;">
        <table class="resp-table" id="clients-table">
          <thead>
            <tr>
              <th>Facility ID</th>
              <th>Organization Name</th>
              <th>API Key</th>
              <th>Status</th>
              <th>Records</th>
              <th>Last Push</th>
              <th>Last Pull</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {{if not .Facilities}}
              <tr><td colspan="8" style="text-align:center;color:#64748b;padding:28px;">No matching client organizations found.</td></tr>
            {{end}}
            {{range .Facilities}}
              <tr>
                <td data-label="Facility ID">
                  <span><code>{{.FacilityID}}</code><button type="button" class="copy-inline" onclick="copyText('{{.FacilityID}}', this)">Copy</button></span>
                </td>
                <td data-label="Organization"><strong>{{.Name}}</strong></td>
                <td data-label="API Key">
                  <span><code>{{.APIKeyPrefix}}</code><button type="button" class="copy-inline" onclick="copyClientKey('{{.FacilityID}}', this)">Copy</button></span>
                </td>
                <td data-label="Status">
                  {{if .Active}}<span class="badge badge-on"><span class="dot-online"></span>Active</span>{{else}}<span class="badge badge-off">Inactive</span>{{end}}
                </td>
                <td data-label="Records"><strong>{{.RecordCount}}</strong></td>
                <td data-label="Last Push" class="muted">{{fmtTime .LastPushAt}}</td>
                <td data-label="Last Pull" class="muted">{{fmtTime .LastPullAt}}</td>
                <td class="actions-cell">
                  <div class="actions">
                    <a class="btn btn-outline btn-sm" href="/clients/{{.FacilityID}}/records">Records</a>
                    <form method="post" action="/clients/{{.FacilityID}}/rotate-key" style="margin:0;" onsubmit="return confirm('Rotate API key for {{.FacilityID}}? The old key stops working immediately.');">
                      <button class="btn btn-outline btn-sm" type="submit">Rotate Key</button>
                    </form>
                    <form method="post" action="/clients/{{.FacilityID}}/toggle-status" style="margin:0;">
                      <button class="btn {{if .Active}}btn-danger{{else}}btn-primary{{end}} btn-sm" type="submit">
                        {{if .Active}}Deactivate{{else}}Activate{{end}}
                      </button>
                    </form>
                  </div>
                </td>
              </tr>
            {{end}}
          </tbody>
        </table>
      </div>
      {{if gt .ClientTotalPages 1}}
      <div class="pagination">
        <span>Showing page <strong>{{.ClientPage}}</strong> of <strong>{{.ClientTotalPages}}</strong> ({{.ClientTotal}} total)</span>
        <div class="page-btns">
          <a class="btn btn-outline btn-sm {{if le .ClientPage 1}}disabled{{end}}" href="/?page={{sub .ClientPage 1}}&limit={{.ClientLimit}}&q={{.ClientQuery}}&status={{.ClientStatus}}">Previous</a>
          <a class="btn btn-outline btn-sm {{if ge .ClientPage .ClientTotalPages}}disabled{{end}}" href="/?page={{add .ClientPage 1}}&limit={{.ClientLimit}}&q={{.ClientQuery}}&status={{.ClientStatus}}">Next</a>
        </div>
      </div>
      {{end}}
    </section>

    {{if .SelectedFac}}
      <section class="panel" id="records-panel">
        <div class="panel-head">
          <div>
            <h2>Synced Records — {{.SelectedFac.Name}}</h2>
            <span class="muted">Facility ID: <code>{{.SelectedFac.FacilityID}}</code> &bull; {{.RecordTotal}} total record(s)</span>
          </div>
          <a href="/" class="btn btn-outline btn-sm">Close</a>
        </div>
        <form method="get" action="/clients/{{.SelectedFac.FacilityID}}/records" class="toolbar">
          <select name="entityType">
            <option value="">All tables</option>
            {{range .EntityTypes}}
              <option value="{{.}}" {{if eq . $.RecordEntityType}}selected{{end}}>{{.}}</option>
            {{end}}
          </select>
          <select name="limit" style="max-width:120px;">
            <option value="25" {{if eq .RecordLimit 25}}selected{{end}}>25 / page</option>
            <option value="50" {{if eq .RecordLimit 50}}selected{{end}}>50 / page</option>
            <option value="100" {{if eq .RecordLimit 100}}selected{{end}}>100 / page</option>
          </select>
          <button type="submit" class="btn btn-outline btn-sm">Filter</button>
        </form>
        <div style="overflow-x:auto;">
          <table class="resp-table">
            <thead>
              <tr><th>Seq</th><th>Table</th><th>Record ID</th><th>Op</th><th>Version</th><th>Updated</th></tr>
            </thead>
            <tbody>
              {{if not .Records}}
                <tr><td colspan="6" style="text-align:center;color:#64748b;padding:22px;">No records found for this filter.</td></tr>
              {{end}}
              {{range .Records}}
                <tr>
                  <td data-label="Seq">{{.ChangeSeq}}</td>
                  <td data-label="Table"><code>{{.EntityType}}</code></td>
                  <td data-label="Record ID">{{.EntityID}}</td>
                  <td data-label="Op">{{.Operation}}</td>
                  <td data-label="Version">v{{.Version}}</td>
                  <td data-label="Updated" class="muted">{{fmtTS .UpdatedAt}}</td>
                </tr>
              {{end}}
            </tbody>
          </table>
        </div>
        {{if gt .RecordTotalPages 1}}
        <div class="pagination">
          <span>Showing page <strong>{{.RecordPage}}</strong> of <strong>{{.RecordTotalPages}}</strong> ({{.RecordTotal}} records)</span>
          <div class="page-btns">
            <a class="btn btn-outline btn-sm {{if le .RecordPage 1}}disabled{{end}}" href="/clients/{{.SelectedFac.FacilityID}}/records?page={{sub .RecordPage 1}}&limit={{.RecordLimit}}&entityType={{.RecordEntityType}}">Previous</a>
            <a class="btn btn-outline btn-sm {{if ge .RecordPage .RecordTotalPages}}disabled{{end}}" href="/clients/{{.SelectedFac.FacilityID}}/records?page={{add .RecordPage 1}}&limit={{.RecordLimit}}&entityType={{.RecordEntityType}}">Next</a>
          </div>
        </div>
        {{end}}
      </section>
    {{end}}

    <details class="settings-box">
      <summary>Security &amp; Admin API Key Settings</summary>
      <div class="settings-body">
        <div class="grid-2" style="margin-top:12px;">
          <div>
            <h2 style="margin:0 0 6px;font-size:.95rem;">Admin API Key</h2>
            <p class="muted" style="margin:0 0 12px;">Bearer key for automated calls to <code>/api/v1/admin/*</code>. Only its SHA-256 hash is stored.</p>
            <form method="post" action="/account/admin-key/generate" onsubmit="return confirm('Generate a new Admin API Key? Any previous generated key will be revoked immediately.');">
              <button type="submit" class="btn btn-primary btn-sm">
                {{if .AdminKeyPrefix}}Rotate Admin API Key{{else}}Generate Admin API Key{{end}}
              </button>
            </form>
          </div>
          <div>
            <h2 style="margin:0 0 8px;font-size:.95rem;">Change Super Admin Password</h2>
            <form method="post" action="/account/password">
              <div class="pw-row">
                <div>
                  <label for="currentPassword">Current Password</label>
                  <input id="currentPassword" name="currentPassword" type="password" required>
                </div>
                <div>
                  <label for="newPassword">New Password (min 8)</label>
                  <input id="newPassword" name="newPassword" type="password" minlength="8" required>
                </div>
                <div>
                  <button type="submit" class="btn btn-outline">Update</button>
                </div>
              </div>
            </form>
          </div>
        </div>
      </div>
    </details>
  </main>

  <div id="toast" role="status" aria-live="polite"></div>

  <script>
    function showToast(msg) {
      var el = document.getElementById('toast');
      el.textContent = msg;
      el.classList.add('show');
      clearTimeout(window.__toastTimer);
      window.__toastTimer = setTimeout(function() { el.classList.remove('show'); }, 1800);
    }

    function copyText(text, btn) {
      if (!navigator.clipboard || !navigator.clipboard.writeText) {
        var ta = document.createElement('textarea');
        ta.value = text;
        document.body.appendChild(ta);
        ta.select();
        document.execCommand('copy');
        document.body.removeChild(ta);
        showToast('Copied to clipboard');
        return;
      }
      navigator.clipboard.writeText(text).then(function() {
        showToast('Copied to clipboard');
        if (btn) {
          var prev = btn.textContent;
          btn.textContent = 'Copied!';
          setTimeout(function() { btn.textContent = prev; }, 1500);
        }
      });
    }

    function copyClientKey(facilityId, btn) {
      fetch('/clients/' + encodeURIComponent(facilityId) + '/api-key', { credentials: 'same-origin' })
        .then(function(res) {
          return res.json().then(function(data) { return { ok: res.ok, data: data }; });
        })
        .then(function(result) {
          if (!result.ok || !result.data.apiKey) {
            showToast(result.data.error || 'Rotate Key once to enable copying');
            return;
          }
          copyText(result.data.apiKey, btn);
        })
        .catch(function() { showToast('Unable to fetch API key'); });
    }

    function filterClients() {
      var q = (document.getElementById('client-search')?.value || '').toLowerCase().trim();
      var st = document.getElementById('client-status-filter')?.value || 'all';
      var rows = document.querySelectorAll('#clients-table tbody tr[data-search]');
      rows.forEach(function(row) {
        var hay = (row.getAttribute('data-search') || '').toLowerCase();
        var rowSt = row.getAttribute('data-status') || '';
        var matchText = !q || hay.indexOf(q) !== -1;
        var matchStatus = st === 'all' || rowSt === st;
        row.style.display = (matchText && matchStatus) ? '' : 'none';
      });
    }
  </script>
</body>
</html>`))
