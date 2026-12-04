package ui

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"strings"
)

// NewHandler serves the local UI. Requests need the token and a loopback Host.
func NewHandler(token string, page []byte) http.Handler {
	return Handler(token, page, nil)
}

// Handler serves the page and the session API. A nil database yields an empty list.
func Handler(token string, page []byte, db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	guard := func(w http.ResponseWriter, r *http.Request) bool {
		if !loopbackHost(r.Host) {
			http.Error(w, "bad host", http.StatusForbidden)
			return false
		}
		if r.URL.Query().Get("token") != token {
			http.Error(w, "token", http.StatusUnauthorized)
			return false
		}
		return true
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	mux.HandleFunc("/api/sessions", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		writeJSON(w, listSessions(db))
	})
	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		writeJSON(w, searchSessions(db, r.URL.Query().Get("q")))
	})
	mux.HandleFunc("/api/session", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		writeJSON(w, sessionDetail(db, r.URL.Query().Get("id")))
	})
	mux.HandleFunc("/api/restore", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r) {
			return
		}
		id := r.URL.Query().Get("id")
		text := ""
		if db != nil && id != "" {
			_ = db.QueryRow(`SELECT p.text FROM part p JOIN message m ON m.id = p.message_id JOIN session s ON s.id = m.session_id WHERE s.native_id = ? LIMIT 1`, id).Scan(&text)
		}
		writeJSON(w, map[string]any{
			"dry_run": true,
			"id":      id,
			"tier":    "R3",
			"file":    "handoff-" + id + ".md",
			"bytes":   len(text),
		})
	})
	return mux
}

type sessionCard struct {
	ID      string `json:"id"`
	Tool    string `json:"tool"`
	Title   string `json:"title"`
	Project string `json:"project"`
	Status  string `json:"status"`
	When    string `json:"when"`
}

type sessionTurn struct {
	Role string `json:"role"`
	Text string `json:"text"`
	Cut  bool   `json:"cut"`
}

type sessionDetailBody struct {
	ID      string        `json:"id"`
	Tool    string        `json:"tool"`
	Title   string        `json:"title"`
	Project string        `json:"project"`
	Turns   []sessionTurn `json:"turns"`
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func listSessions(db *sql.DB) []sessionCard {
	if db == nil {
		return []sessionCard{}
	}
	rows, err := db.Query(`SELECT s.native_id, src.tool, s.title, s.project_path, s.parse_status, IFNULL(s.started_at, '')
		FROM session s JOIN source src ON src.id = s.source_id
		ORDER BY (
			SELECT MAX(IFNULL(s2.started_at, ''))
			FROM session s2 JOIN source src2 ON src2.id = s2.source_id
			WHERE src2.tool = src.tool
		) DESC, src.tool, IFNULL(s.started_at, '') DESC, s.native_id LIMIT 300`)
	if err != nil {
		return []sessionCard{}
	}
	return scanCards(rows)
}

func searchSessions(db *sql.DB, q string) []sessionCard {
	q = strings.TrimSpace(q)
	if db == nil || q == "" {
		return listSessions(db)
	}
	q = strings.NewReplacer("%", "", "_", "").Replace(q)
	like := "%" + q + "%"
	rows, err := db.Query(`SELECT DISTINCT s.native_id, src.tool, s.title, s.project_path, s.parse_status, IFNULL(s.started_at, '')
		FROM session s
		JOIN source src ON src.id = s.source_id
		LEFT JOIN message m ON m.session_id = s.id
		LEFT JOIN part p ON p.message_id = m.id
		WHERE s.native_id LIKE ? OR s.title LIKE ? OR s.project_path LIKE ? OR src.tool LIKE ? OR p.text LIKE ?
		ORDER BY (
			SELECT MAX(IFNULL(s2.started_at, ''))
			FROM session s2 JOIN source src2 ON src2.id = s2.source_id
			WHERE src2.tool = src.tool
		) DESC, src.tool, IFNULL(s.started_at, '') DESC, s.native_id LIMIT 100`, like, like, like, like, like)
	if err != nil {
		return []sessionCard{}
	}
	return scanCards(rows)
}

func scanCards(rows *sql.Rows) []sessionCard {
	defer rows.Close()
	out := []sessionCard{}
	for rows.Next() {
		var c sessionCard
		if err := rows.Scan(&c.ID, &c.Tool, &c.Title, &c.Project, &c.Status, &c.When); err == nil {
			if c.Title == "" || c.Title == c.ID {
				if len(c.ID) > 8 {
					c.Title = c.ID[:8]
				} else {
					c.Title = c.ID
				}
			}
			out = append(out, c)
		}
	}
	return out
}

func sessionDetail(db *sql.DB, id string) sessionDetailBody {
	body := sessionDetailBody{ID: id, Turns: []sessionTurn{}}
	if db == nil || id == "" {
		return body
	}
	_ = db.QueryRow(`SELECT src.tool, s.title, s.project_path
		FROM session s JOIN source src ON src.id = s.source_id
		WHERE s.native_id = ?`, id).Scan(&body.Tool, &body.Title, &body.Project)
	if body.Title == "" {
		body.Title = id
	}
	rows, err := db.Query(`SELECT m.role, p.text FROM part p
		JOIN message m ON m.id = p.message_id
		JOIN session s ON s.id = m.session_id
		WHERE s.native_id = ? ORDER BY m.seq, p.id LIMIT 80`, id)
	if err != nil {
		return body
	}
	defer rows.Close()
	for rows.Next() {
		var role, text string
		if err := rows.Scan(&role, &text); err != nil {
			continue
		}
		if strings.TrimSpace(text) == "" {
			continue
		}
		cut := false
		if len([]rune(text)) > 4000 {
			text = string([]rune(text)[:4000])
			cut = true
		}
		body.Turns = append(body.Turns, sessionTurn{Role: role, Text: text, Cut: cut})
	}
	return body
}

func loopbackHost(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}
	h = strings.Trim(h, "[]")
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func Token() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// Listen is 127.0.0.1 only.
func Listen(addr string) (net.Listener, error) {
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	return net.Listen("tcp", addr)
}

func Serve(ln net.Listener, h http.Handler) error {
	return http.Serve(ln, h)
}

const Page = `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>asv</title>
<style>
  :root { color-scheme: light; --bg:#f4f1ea; --ink:#1c1915; --muted:#5e584f; --line:#ddd6c8; --card:#fffdf8; --accent:#0f6e56; --user:#e7f2ee; --assist:#fffdf8; }
  * { box-sizing: border-box; }
  body { margin:0; min-height:100vh; background:var(--bg); color:var(--ink); font:16px/1.45 "Segoe UI", sans-serif; }
  header { display:flex; justify-content:space-between; gap:16px; align-items:end; padding:20px 24px 12px; }
  h1 { margin:0; font-size:1.4rem; }
  .mark { margin:0 0 2px; letter-spacing:.14em; text-transform:uppercase; font-size:.72rem; color:var(--accent); }
  #count { margin:0; color:var(--muted); }
  .layout { display:grid; grid-template-columns:340px 1fr; gap:16px; height:calc(100vh - 92px); padding:0 16px 16px; }
  .pane { background:var(--card); border:1px solid var(--line); border-radius:14px; min-height:0; display:flex; flex-direction:column; }
  .list-head { padding:14px; border-bottom:1px solid var(--line); }
  label { display:block; font-size:.8rem; color:var(--muted); margin-bottom:6px; }
  input { width:100%; font:inherit; padding:10px 12px; border-radius:10px; border:1px solid var(--line); background:#fff; }
  input:focus { outline:2px solid var(--accent); outline-offset:1px; }
  #status { min-height:1.2em; margin:8px 0 0; color:var(--muted); font-size:.85rem; }
  #list { list-style:none; margin:0; padding:8px; overflow:auto; }
  #list button { width:100%; text-align:left; font:inherit; border:0; background:transparent; border-radius:10px; padding:10px; cursor:pointer; }
  #list button:hover, #list button:focus { background:#f3efe6; outline:none; }
  #list button[aria-current="true"] { background:var(--user); }
  .tool { display:inline-block; font-size:.72rem; letter-spacing:.04em; text-transform:uppercase; color:var(--accent); margin-bottom:2px; }
  .title { display:block; font-weight:600; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
  .group { position:sticky; top:0; background:var(--card); padding:4px 4px 0; }
  .group button { width:100%; text-align:left; font:inherit; letter-spacing:.08em; text-transform:uppercase; color:var(--accent); background:transparent; border:0; border-radius:8px; padding:8px; cursor:pointer; }
  .group button::before { content:"▸  "; }
  .group button[aria-expanded="true"]::before { content:"▾  "; }
  #list li.item[hidden] { display:none; }
  .when { display:block; color:var(--muted); font-size:.75rem; margin-top:2px; }
  .project { display:block; color:var(--muted); font-size:.82rem; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
  #detail { overflow:auto; padding:20px 22px 32px; }
  .empty { color:var(--muted); margin:24px; }
  .turn { margin:0 0 12px; padding:12px 14px; border-radius:12px; white-space:pre-wrap; word-break:break-word; }
  .turn.user { background:var(--user); }
  .turn.assistant, .turn.system, .turn.tool { background:#f7f4ee; border:1px solid var(--line); }
  .role { display:block; font-size:.75rem; text-transform:uppercase; letter-spacing:.06em; color:var(--muted); margin-bottom:4px; }
  .cut { color:var(--muted); font-size:.85rem; }
  @media (max-width:800px) { .layout { grid-template-columns:1fr; height:auto; } .pane { max-height:70vh; } }
</style>
<header>
  <div><p class="mark">asv</p><h1>Sessions</h1></div>
  <p id="count" aria-live="polite"></p>
</header>
<div class="layout">
  <section class="pane" aria-label="Session list">
    <div class="list-head">
      <label for="q">Search</label>
      <input id="q" type="search" placeholder="Words, tool, or project" autocomplete="off">
      <p id="status" role="status"></p>
    </div>
    <ul id="list"></ul>
  </section>
  <article class="pane" id="detail" aria-live="polite"><p class="empty">Choose a session to read it.</p></article>
</div>
<script>
const token = new URLSearchParams(location.search).get("token");
const list = document.getElementById("list");
const status = document.getElementById("status");
const count = document.getElementById("count");
const detail = document.getElementById("detail");
let current = "";
let timer = 0;
function esc(s) { return (s || "").replace(/[&<>"]/g, c => ({ "&":"&amp;", "<":"&lt;", ">":"&gt;", '"':"&quot;" }[c])); }
async function fetchJSON(path) {
  const res = await fetch(path);
  if (!res.ok) throw new Error("Could not load sessions");
  return res.json();
}
function whenLabel(value) {
  if (!value) return "";
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return value.slice(0, 16).replace("T", " ");
  return d.toLocaleString(undefined, { year: "numeric", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" });
}
function renderList(rows, q) {
  list.replaceChildren();
  count.textContent = rows.length + (rows.length === 1 ? " session" : " sessions");
  if (!rows.length) {
    status.textContent = "No sessions match.";
    return;
  }
  status.textContent = "";
  const expanded = Boolean(q);
  let lastTool = "";
  let groupItems = [];
  function finishGroup() {
    for (const item of groupItems) item.hidden = !expanded;
  }
  for (const row of rows) {
    if (row.tool !== lastTool) {
      finishGroup();
      groupItems = [];
      const mine = groupItems;
      const head = document.createElement("li");
      head.className = "group";
      const toggle = document.createElement("button");
      toggle.type = "button";
      toggle.textContent = row.tool + " (" + rows.filter(r => r.tool === row.tool).length + ")";
      toggle.setAttribute("aria-expanded", expanded ? "true" : "false");
      toggle.addEventListener("click", () => {
        const open = toggle.getAttribute("aria-expanded") !== "true";
        toggle.setAttribute("aria-expanded", open ? "true" : "false");
        for (const item of mine) item.hidden = !open;
      });
      head.append(toggle);
      list.append(head);
      lastTool = row.tool;
    }
    const li = document.createElement("li");
    li.className = "item";
    groupItems.push(li);
    const btn = document.createElement("button");
    btn.type = "button";
    btn.dataset.id = row.id;
    btn.setAttribute("aria-current", row.id === current ? "true" : "false");
    btn.innerHTML = '<span class="title">' + esc(row.title) + '</span><span class="project">' + esc(row.project) + '</span><span class="when">' + esc(whenLabel(row.when)) + '</span>';
    btn.addEventListener("click", () => {
      current = row.id;
      for (const b of list.querySelectorAll("button")) b.setAttribute("aria-current", b.dataset.id === current ? "true" : "false");
      openSession(row);
    });
    li.append(btn);
    list.append(li);
  }
  finishGroup();
}
async function load(q) {
  status.textContent = "Loading…";
  try {
    const path = q ? "/api/search?token=" + token + "&q=" + encodeURIComponent(q) : "/api/sessions?token=" + token;
    renderList(await fetchJSON(path), q);
  } catch (err) {
    status.textContent = err.message;
    list.replaceChildren();
  }
}
async function openSession(row) {
  current = row.id;
  for (const btn of list.querySelectorAll("button")) btn.setAttribute("aria-current", "false");
  detail.innerHTML = '<p class="empty">Loading…</p>';
  try {
    const data = await fetchJSON("/api/session?token=" + token + "&id=" + encodeURIComponent(row.id));
    const head = '<p class="mark">' + esc(data.tool) + '</p><h2>' + esc(data.title) + '</h2><p class="project">' + esc(data.project) + '</p>';
    const turns = (data.turns || []).map(t => '<div class="turn ' + esc(t.role) + '"><span class="role">' + esc(t.role) + '</span>' + esc(t.text) + (t.cut ? '<div class="cut">Truncated for reading. asv show prints the rest.</div>' : '') + '</div>').join("");
    detail.innerHTML = head + '<p><button type="button" id="dry">Preview restore</button></p><pre id="dryout"></pre>' + (turns || '<p class="empty">This session has no stored turns.</p>');
    document.getElementById("dry").addEventListener("click", async () => {
      const plan = await fetchJSON("/api/restore?token=" + token + "&id=" + encodeURIComponent(row.id));
      document.getElementById("dryout").textContent = plan.tier + " " + plan.file + " (" + plan.bytes + " bytes, dry-run)";
    });
  } catch (err) {
    detail.innerHTML = '<p class="empty">' + esc(err.message) + '</p>';
  }
}
document.getElementById("q").addEventListener("input", (e) => {
  clearTimeout(timer);
  timer = setTimeout(() => load(e.target.value.trim()), 180);
});
load("");
</script>`
