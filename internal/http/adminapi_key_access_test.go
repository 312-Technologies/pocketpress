package http

import (
	archivezip "archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/pocketpress/pocketpress/internal/analytics"
	"github.com/pocketpress/pocketpress/internal/apikey"
	"github.com/pocketpress/pocketpress/internal/http/adminapi"
)

func TestManagementAPIKey(t *testing.T) {
	env := newTestEnv(t, false)
	env.setup(t)
	issue := func(scopes ...string) string {
		_, key := env.createAPIKeyViaAPI(t, map[string]any{"name": "Publishing test", "scopes": scopes})
		return key
	}
	call := func(client *http.Client, key, method, path, body string, want int) map[string]any {
		t.Helper()
		req, err := http.NewRequest(method, env.srv.URL+"/api/admin/v1/"+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		buf, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, res.StatusCode, want, buf)
		}
		var result map[string]any
		if len(buf) > 0 {
			if err := json.Unmarshal(buf, &result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	client := http.DefaultClient
	reader := issue("content:read", "preview:read")
	writer := issue("draft:write", "draft:read")
	id, publisher := env.createAPIKeyViaAPI(t, map[string]any{"name": "Publisher", "scopes": []string{"draft:write", "draft:read", "content:publish"}})
	call(env.client, "invalid", "GET", "posts", "", 401)
	call(env.client, reader, "GET", "posts", "", 403)
	call(client, reader, "POST", "posts", "{}", 403)
	call(client, publisher, "GET", "api-keys", "", 403)
	call(client, publisher, "GET", "agent-keys", "", 403)
	call(client, publisher, "GET", "settings", "", 403)
	call(client, publisher, "GET", "forms", "", 403)
	call(client, issue("analytics:read"), "GET", "analytics/settings", "", 200)
	call(client, issue("forms:read"), "GET", "forms", "", 200)
	call(client, issue("settings:read"), "GET", "settings", "", 200)
	call(client, writer, "POST", "posts/import/markdown", "{}", 403)
	call(client, writer, "GET", "posts", "", 200)
	for _, kind := range []string{"post", "page"} {
		post := call(client, writer, "POST", "posts", `{"kind":"`+kind+`","title":"Sample `+kind+`","content_html":"<p>Hello</p>","status":"published"}`, 201)["post"].(map[string]any)
		if post["status"] != "draft" || (kind == "page" && post["kind"] != kind) {
			t.Fatalf("unexpected draft: %v", post)
		}
		path := "posts/" + post["id"].(string)
		call(client, writer, "PATCH", path, `{"title":"Updated"}`, 200)
		call(client, writer, "POST", path+"/publish", "", 403)
		call(client, writer, "POST", path+"/schedule", "{}", 403)
		call(client, publisher, "POST", path+"/review/publish", "{}", 403)
		call(client, issue("content:review"), "POST", path+"/review/publish", "{}", 403)
		schedule := `{"scheduled_for":"` + time.Now().UTC().Add(24*time.Hour).Format(time.RFC3339) + `"}`
		call(client, publisher, "POST", path+"/schedule", schedule, 200)
		call(client, writer, "PATCH", path, `{"title":"Denied"}`, 403)
		live := call(client, publisher, "POST", path+"/publish", "", 200)["post"].(map[string]any)
		if live["status"] != "published" || live["title"] != "Updated" {
			t.Fatal(live)
		}
		call(client, writer, "PATCH", path, `{"title":"Denied"}`, 403)
		call(client, writer, "PATCH", path+"/working-draft", `{"title":"New version"}`, 200)
		call(client, writer, "POST", path+"/working-draft/publish", "", 403)
		call(client, publisher, "POST", path+"/working-draft/schedule", schedule, 200)
		call(client, writer, "PATCH", path+"/working-draft", `{"title":"Denied"}`, 403)
		call(client, publisher, "POST", path+"/working-draft/publish", "", 200)
		call(client, publisher, "DELETE", path, "", 403)
		call(client, publisher, "POST", path+"/unpublish", "", 200)
		call(client, issue("content:delete"), "DELETE", path, "", 204)
	}
	// No administration permission is implicit in a publisher credential.
	for _, route := range []string{"auth/me", "users", "backups", "settings/database", "invitations"} {
		call(client, publisher, "GET", route, "", 403)
	}
	adminKey := issue("account:read", "account:write", "users:read", "users:write", "invitations:write", "database:read")
	me := call(client, adminKey, "GET", "auth/me", "", 200)["user"].(map[string]any)
	call(client, adminKey, "PATCH", "auth/me", `{"bio":"Editor profile"}`, 200)
	call(client, adminKey, "PATCH", "auth/me", `{"password":"example password"}`, 403)
	call(client, adminKey, "GET", "users", "", 200)
	call(client, adminKey, "PATCH", "users/"+me["id"].(string), `{"active":false}`, 403)
	call(client, adminKey, "POST", "users", `{"name":"Owner","email":"owner2@example.org","password":"example password","role":"owner"}`, 403)
	editor := call(client, adminKey, "POST", "users", `{"name":"New","email":"new@example.org","password":"example password","role":"editor"}`, 201)["user"].(map[string]any)
	call(client, adminKey, "PATCH", "users/"+editor["id"].(string), `{"role":"owner"}`, 403)
	call(client, adminKey, "PATCH", "users/"+editor["id"].(string), `{"active":false}`, 200)
	call(client, adminKey, "POST", "invitations", `{"email":"boss@example.org","role":"owner"}`, 403)
	invite := call(client, adminKey, "POST", "invitations", `{"email":"friend@example.org","role":"editor"}`, 201)["invitation"].(map[string]any)
	call(client, adminKey, "DELETE", "invitations/"+invite["id"].(string), "", 204)
	call(client, adminKey, "GET", "settings/database", "", 200)
	call(client, adminKey, "POST", "settings/database/trial/claim", "{}", 403)
	call(client, issue("database:claim"), "POST", "settings/database/trial/claim", "{}", 409)
	backupKey := issue("backups:create", "backups:read")
	call(client, backupKey, "GET", "backups", "", 200)
	archive := call(client, backupKey, "POST", "backups", "{}", 201)["name"].(string)
	call(client, backupKey, "GET", "backups/"+archive, "", 403)
	download, _ := http.NewRequest("GET", env.srv.URL+"/api/admin/v1/backups/"+archive, nil)
	download.Header.Set("Authorization", "Bearer "+issue("backups:download"))
	zip, err := client.Do(download)
	if err != nil {
		t.Fatal(err)
	}
	buf, err := io.ReadAll(zip.Body)
	zip.Body.Close()
	if err != nil || zip.StatusCode != 200 || !strings.HasPrefix(string(buf), "PK") {
		t.Fatalf("invalid backup %d", zip.StatusCode)
	}
	backupZIP, err := archivezip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	if err != nil || len(backupZIP.File) == 0 {
		t.Fatalf("cannot open backup archive: %v", err)
	}
	for _, entry := range backupZIP.File {
		f, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		_, err = io.Copy(io.Discard, f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	expiry := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	parentID, parent := env.createAPIKeyViaAPI(t, map[string]any{"name": "Issuer", "expires_at": expiry, "scopes": []string{"keys:create", "draft:read", "media:read", "content:read"}})
	call(client, parent, "POST", "api-keys", `{"name":"excess","scopes":["content:publish"]}`, 403)
	call(client, parent, "POST", "api-keys", `{"name":"recursive","scopes":["keys:create"]}`, 403)
	call(client, parent, "POST", "api-keys", `{"name":"late","scopes":["draft:read"],"expires_at":"2099-01-01T00:00:00Z"}`, 403)
	call(client, parent, "POST", "agent-keys", `{"name":"defaults"}`, 403)
	call(client, parent, "POST", "agent-keys", `{"name":"overreach","scopes":["content:read"]}`, 403)
	child := call(client, parent, "POST", "api-keys", `{"name":"child","scopes":["draft:read"]}`, 201)
	if child["api_key"].(map[string]any)["expires_at"] != expiry.Format(time.RFC3339) {
		t.Fatal("child did not inherit expiry")
	}
	call(client, child["key"].(string), "GET", "posts", "", 200)
	agent := call(client, parent, "POST", "agent-keys", `{"name":"agent","scopes":["media:read"]}`, 201)
	agentCheck := func(want int) {
		req, _ := http.NewRequest("GET", env.srv.URL+"/api/agent/v1/capabilities", nil)
		req.Header.Set("Authorization", "Bearer "+agent["token"].(string))
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("agent status %d want %d", res.StatusCode, want)
		}
	}
	agentCheck(200)
	call(client, issue("keys:revoke"), "POST", "api-keys/"+parentID+"/revoke", "", 200)
	call(client, child["key"].(string), "GET", "posts", "", 401)
	agentCheck(401)
	call(client, issue("keys:delete"), "DELETE", "api-keys/"+parentID, "", 204)
	var count int
	if err := env.db.QueryRow("SELECT count(*) FROM api_keys WHERE parent_id=?", parentID).Scan(&count); err != nil || count != 0 {
		t.Fatal("delegated keys not deleted")
	}

	agents := env.do(t, "GET", "/api/admin/v1/agent-keys", nil)
	raw, _ := readJSON(t, agents)
	if strings.Contains(string(raw), "Publisher") {
		t.Fatal("management key listed as agent")
	}
	resp := env.do(t, "POST", "/api/admin/v1/api-keys/"+id+"/revoke", nil)
	resp.Body.Close()
	call(client, publisher, "GET", "posts", "", 401)
	if _, err := env.db.Exec("UPDATE users SET active = 0"); err != nil {
		t.Fatal(err)
	}
	call(client, writer, "GET", "posts", "", 401)
}

func TestKeyPermissionCatalog(t *testing.T) {
	routes := registeredPatterns{}
	new(adminapi.Handler).Register(routes)
	analytics.Register(routes, nil, nil, nil, func(h http.Handler) http.Handler { return h })
	for _, permission := range apikey.Permissions() {
		for _, route := range permission.Operations {
			method, path, _ := strings.Cut(route, " ")
			pattern := method + " /api/admin/v1/" + path
			if !routes[pattern] {
				t.Errorf("unknown API key operation %s", pattern)
			}
		}
	}
}
