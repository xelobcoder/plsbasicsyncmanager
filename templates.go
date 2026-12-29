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
	Error          string
	Notice         string
	Username       string
	CreatedKey     string
	CreatedLabel   string
	CreatedID      string
	CreatedName    string
	AdminKeyPrefix string
	TotalClients   int
	ActiveClients  int
	TotalRecords   int64
	Facilities     []FacilityView
	SelectedFac    *Facility
	Records        []SyncedRecord
	ServerOrigin   string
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
}

var loginTmpl = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>PLS Sync Manager — Super Admin Login</title>
  <style>
    * { box-sizing: border-box; }
    body { margin: 0; font-family: system-ui, -apple-system, Segoe UI, Roboto, sans-serif; background: radial-gradient(circle at top, #1e293b 0%, #0f172a 60%); color: #e2e8f0; min-height: 100vh; display: flex; align-items: center; justify-content: center; padding: 16px; }
    .card { width: 100%; max-width: 410px; background: #1e293b; border: 1px solid #334155; border-radius: 14px; padding: 30px; box-shadow: 0 24px 60px rgba(0,0,0,.45); }
    .brand { display: flex; align-items: center; gap: 10px; margin-bottom: 10px; }
    .mark { width: 34px; height: 34px; border-radius: 9px; background: #2563eb; color: #fff; font-weight: 800; display: flex; align-items: center; justify-content: center; font-size: .9rem; }
    h1 { margin: 0; font-size: 1.25rem; color: #fff; }
    p { margin: 0 0 20px; color: #94a3b8; font-size: .88rem; }
    label { display: block; font-size: .82rem; font-weight: 600; margin-bottom: 6px; color: #cbd5e1; }
    input { width: 100%; padding: 10px 12px; border-radius: 8px; border: 1px solid #475569; background: #0f172a; color: #fff; font-size: .95rem; margin-bottom: 14px; }
    input:focus { outline: 2px solid #2563eb; border-color: #2563eb; }
    button { width: 100%; padding: 11px 14px; border: 0; border-radius: 8px; background: #2563eb; color: #fff; font-weight: 600; font-size: .95rem; cursor: pointer; margin-top: 4px; }
    button:hover { background: #1d4ed8; }
    .err { background: rgba(239,68,68,.15); border: 1px solid rgba(239,68,68,.4); color: #fecaca; padding: 10px 12px; border-radius: 8px; font-size: .85rem; margin-bottom: 14px; }
    .foot { margin-top: 16px; text-align: center; font-size: .78rem; color: #64748b; }
  </style>
</head>
<body>
  <div class="card">
    <div class="brand">
      <div class="mark">PS</div>
      <div><h1>PLS Sync Manager</h1></div>
    </div>
    <p>Super Admin access for managing client organizations, facility IDs, and API keys.</p>
    {{if .Error}}<div class="err">{{.Error}}</div>{{end}}
    <form method="post" action="/login">
      <label for="username">Username</label>
      <input id="username" name="username" type="text" required placeholder="admin" autofocus autocomplete="username">
      <label for="password">Password</label>
      <input id="password" name="password" type="password" required placeholder="Enter password" autocomplete="current-password">
      <button type="submit">Sign In</button>
    </form>
    <div class="foot">Single Super Admin Portal &bull; PrimeLabsys</div>
  </div>
</body>
</html>`))

var dashboardTmpl = template.Must(template.New("dashboard").Funcs(funcMap).Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>PLS Sync Manager — Super Admin</title>
  <style>
    * { box-sizing: border-box; }
    body { margin: 0; font-family: system-ui, -apple-system, Segoe UI, Roboto, sans-serif; background: #f1f5f9; color: #0f172a; }
    header { background: #0f172a; color: #fff; padding: 14px 24px; display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
    .brand { display: flex; align-items: center; gap: 10px; }
    .mark { width: 32px; height: 32px; border-radius: 8px; background: #2563eb; color: #fff; font-weight: 800; display: flex; align-items: center; justify-content: center; font-size: .85rem; }
    header h1 { margin: 0; font-size: 1.05rem; }
    header small { color: #94a3b8; font-size: .78rem; display: block; }
    .hdr-right { display: flex; align-items: center; gap: 10px; }
    .user-pill { background: #1e293b; border: 1px solid #334155; color: #e2e8f0; padding: 5px 10px; border-radius: 999px; font-size: .78rem; }
    .container { max-width: 1160px; margin: 0 auto; padding: 20px 16px 48px; }
    .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(190px, 1fr)); gap: 12px; margin-bottom: 18px; }
    .stat { background: #fff; border: 1px solid #e2e8f0; border-radius: 10px; padding: 14px 16px; }
    .stat .label { font-size: .75rem; color: #64748b; text-transform: uppercase; letter-spacing: .04em; }
    .stat .val { font-size: 1.45rem; font-weight: 700; margin-top: 4px; }
    .grid-2 { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin-bottom: 18px; }
    @media (max-width: 820px) { .grid-2 { grid-template-columns: 1fr; } }
    .panel { background: #fff; border: 1px solid #e2e8f0; border-radius: 10px; padding: 18px; margin-bottom: 18px; }
    .panel h2 { margin: 0 0 12px; font-size: .98rem; }
    .form-row { display: grid; grid-template-columns: 2fr 1fr auto; gap: 10px; align-items: end; }
    .pw-row { display: grid; grid-template-columns: 1fr 1fr auto; gap: 10px; align-items: end; }
    @media (max-width: 720px) { .form-row, .pw-row { grid-template-columns: 1fr; } }
    label { display: block; font-size: .78rem; font-weight: 600; color: #475569; margin-bottom: 4px; }
    input[type=text], input[type=password] { width: 100%; padding: 8px 10px; border: 1px solid #cbd5e1; border-radius: 7px; font-size: .9rem; }
    input:focus { outline: 2px solid #2563eb; border-color: #2563eb; }
    .btn { display: inline-flex; align-items: center; gap: 6px; padding: 8px 14px; border-radius: 7px; border: 1px solid transparent; font-size: .84rem; font-weight: 600; cursor: pointer; text-decoration: none; white-space: nowrap; }
    .btn-primary { background: #2563eb; color: #fff; }
    .btn-primary:hover { background: #1d4ed8; }
    .btn-outline { background: #fff; border-color: #cbd5e1; color: #0f172a; }
    .btn-outline:hover { background: #f8fafc; }
    .btn-danger { background: #fff; border-color: #fca5a5; color: #b91c1c; }
    .btn-danger:hover { background: #fef2f2; }
    .btn-sm { padding: 5px 10px; font-size: .78rem; }
    .alert { padding: 12px 14px; border-radius: 8px; margin-bottom: 16px; font-size: .88rem; }
    .alert-ok { background: #ecfdf5; border: 1px solid #6ee7b7; color: #065f46; }
    .alert-err { background: #fef2f2; border: 1px solid #fca5a5; color: #991b1b; }
    .key-box { background: #0f172a; color: #38bdf8; padding: 10px 12px; border-radius: 7px; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: .86rem; word-break: break-all; margin: 8px 0; display: flex; justify-content: space-between; align-items: center; gap: 10px; }
    .copy-btn { background: #334155; color: #fff; border: 0; border-radius: 5px; padding: 4px 10px; font-size: .75rem; cursor: pointer; flex-shrink: 0; }
    .copy-btn:hover { background: #475569; }
    table { width: 100%; border-collapse: collapse; font-size: .85rem; }
    th, td { text-align: left; padding: 10px 8px; border-bottom: 1px solid #e2e8f0; vertical-align: middle; }
    th { font-size: .74rem; text-transform: uppercase; color: #64748b; background: #f8fafc; }
    .badge { display: inline-block; padding: 2px 8px; border-radius: 999px; font-size: .73rem; font-weight: 600; }
    .badge-on { background: #dcfce7; color: #166534; }
    .badge-off { background: #e2e8f0; color: #475569; }
    .actions { display: flex; gap: 6px; flex-wrap: wrap; }
    code { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: .82rem; background: #f1f5f9; padding: 1px 5px; border-radius: 4px; }
    .muted { color: #64748b; font-size: .82rem; }
  </style>
</head>
<body>
  <header>
    <div class="brand">
      <div class="mark">PS</div>
      <div>
        <h1>PLS Sync Manager</h1>
        <small>Multi-Tenant Sync Hub &bull; {{.ServerOrigin}}</small>
      </div>
    </div>
    <div class="hdr-right">
      <span class="user-pill">Super Admin: <strong>{{.Username}}</strong></span>
      <form method="post" action="/logout"><button class="btn btn-outline btn-sm" type="submit">Log Out</button></form>
    </div>
  </header>

  <div class="container">
    {{if .Error}}<div class="alert alert-err">{{.Error}}</div>{{end}}
    {{if .Notice}}<div class="alert alert-ok">{{.Notice}}</div>{{end}}

    {{if .CreatedKey}}
      <div class="alert alert-ok">
        <strong>Copy this {{if .CreatedLabel}}{{.CreatedLabel}}{{else}}API key{{end}} now — it will not be shown again.</strong>
        {{if .CreatedID}}
          <div style="margin-top:6px;font-size:.84rem;">
            Client: <strong>{{.CreatedName}}</strong> &bull; Facility ID: <code>{{.CreatedID}}</code> &bull; Server URL: <code>{{.ServerOrigin}}</code>
          </div>
        {{end}}
        <div class="key-box">
          <span id="generated-secret">{{.CreatedKey}}</span>
          <button type="button" class="copy-btn" onclick="copySecret(this)">Copy</button>
        </div>
        {{if .CreatedID}}
          <small>Enter the Server URL, Facility ID, and API Key in the client's <strong>pls-basic → Platform → Cloud Sync</strong> page and enable Hybrid Mode.</small>
        {{end}}
      </div>
    {{end}}

    <div class="stats">
      <div class="stat"><div class="label">Total Clients</div><div class="val">{{.TotalClients}}</div></div>
      <div class="stat"><div class="label">Active Clients</div><div class="val">{{.ActiveClients}}</div></div>
      <div class="stat"><div class="label">Synced Records</div><div class="val">{{.TotalRecords}}</div></div>
      <div class="stat">
        <div class="label">Admin API Key</div>
        <div class="val" style="font-size:1rem;margin-top:8px;">
          {{if .AdminKeyPrefix}}<code>{{.AdminKeyPrefix}}</code>{{else}}<span class="muted">Not generated yet</span>{{end}}
        </div>
      </div>
    </div>

    <div class="grid-2">
      <div class="panel" style="margin-bottom:0;">
        <h2>Admin API Key (for automation / scripts)</h2>
        <p class="muted" style="margin-top:0;">Generate or rotate the bearer key used by <code>/api/v1/admin/*</code>. Only its SHA-256 hash is stored.</p>
        <form method="post" action="/account/admin-key/generate" onsubmit="return confirm('Generate a new Admin API Key? Any previous generated key will be revoked immediately.');">
          <button type="submit" class="btn btn-primary btn-sm">
            {{if .AdminKeyPrefix}}Rotate Admin API Key{{else}}Generate Admin API Key{{end}}
          </button>
        </form>
      </div>

      <div class="panel" style="margin-bottom:0;">
        <h2>Change Super Admin Password</h2>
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
              <button type="submit" class="btn btn-outline btn-sm">Update</button>
            </div>
          </div>
        </form>
      </div>
    </div>

    <div class="panel">
      <h2>Onboard New Client Organization</h2>
      <form method="post" action="/clients">
        <div class="form-row">
          <div>
            <label for="name">Organization / Facility Name</label>
            <input id="name" name="name" type="text" required placeholder="e.g. VitalScan Diagnostic Lab">
          </div>
          <div>
            <label for="facilityId">Facility ID (optional)</label>
            <input id="facilityId" name="facilityId" type="text" placeholder="Auto-generated if blank">
          </div>
          <div>
            <button type="submit" class="btn btn-primary">Add Client &amp; Generate Key</button>
          </div>
        </div>
      </form>
    </div>

    <div class="panel">
      <h2>Registered Clients ({{.TotalClients}})</h2>
      <div style="overflow-x:auto;">
        <table>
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
              <tr><td colspan="8" style="text-align:center;color:#64748b;padding:24px;">No client organizations onboarded yet.</td></tr>
            {{end}}
            {{range .Facilities}}
              <tr>
                <td><code>{{.FacilityID}}</code></td>
                <td><strong>{{.Name}}</strong></td>
                <td><code>{{.APIKeyPrefix}}</code></td>
                <td>
                  {{if .Active}}<span class="badge badge-on">Active</span>{{else}}<span class="badge badge-off">Inactive</span>{{end}}
                </td>
                <td>{{.RecordCount}}</td>
                <td>{{fmtTime .LastPushAt}}</td>
                <td>{{fmtTime .LastPullAt}}</td>
                <td>
                  <div class="actions">
                    <a class="btn btn-outline btn-sm" href="/clients/{{.FacilityID}}/records">Records</a>
                    <form method="post" action="/clients/{{.FacilityID}}/rotate-key" onsubmit="return confirm('Rotate API key for {{.FacilityID}}? The old key stops working immediately.');">
                      <button class="btn btn-outline btn-sm" type="submit">Rotate Key</button>
                    </form>
                    <form method="post" action="/clients/{{.FacilityID}}/toggle-status">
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
    </div>

    {{if .SelectedFac}}
      <div class="panel">
        <div style="display:flex;justify-content:space-between;align-items:center;gap:12px;flex-wrap:wrap;margin-bottom:12px;">
          <h2 style="margin:0;">Synced Records — {{.SelectedFac.Name}} (<code>{{.SelectedFac.FacilityID}}</code>)</h2>
          <a href="/" class="btn btn-outline btn-sm">Close</a>
        </div>
        <div style="overflow-x:auto;">
          <table>
            <thead>
              <tr><th>Seq</th><th>Table</th><th>Record ID</th><th>Op</th><th>Version</th><th>Updated</th></tr>
            </thead>
            <tbody>
              {{if not .Records}}
                <tr><td colspan="6" style="text-align:center;color:#64748b;padding:18px;">No records synced for this client yet.</td></tr>
              {{end}}
              {{range .Records}}
                <tr>
                  <td>{{.ChangeSeq}}</td>
                  <td><code>{{.EntityType}}</code></td>
                  <td>{{.EntityID}}</td>
                  <td>{{.Operation}}</td>
                  <td>v{{.Version}}</td>
                  <td>{{fmtTS .UpdatedAt}}</td>
                </tr>
              {{end}}
            </tbody>
          </table>
        </div>
      </div>
    {{end}}
  </div>

  <script>
    function copySecret(btn) {
      var text = document.getElementById('generated-secret').textContent;
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(text).then(function() {
          btn.textContent = 'Copied!';
          setTimeout(function() { btn.textContent = 'Copy'; }, 1800);
        });
      }
    }
  </script>
</body>
</html>`))
