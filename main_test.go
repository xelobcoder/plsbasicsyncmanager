package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestSuperAdminLoginGenerateAdminKeyAndClient(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "manager.sqlite")
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	conn.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = conn.Close() })
	db, err := gorm.Open(sqlite.Dialector{DriverName: "sqlite", Conn: conn}, &gorm.Config{
		Logger:  logger.Default.LogMode(logger.Silent),
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := migrateDB(db); err != nil {
		t.Fatal(err)
	}

	app := buildApp(db, "")

	// Unauthenticated dashboard redirects to /login
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/login" {
		t.Fatalf("expected redirect to /login, got %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}

	// Wrong password fails
	badForm := url.Values{"username": {defaultAdminUser}, "password": {"wrong"}}
	req = httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(badForm.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err = app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d", resp.StatusCode)
	}

	// Default Super Admin credentials succeed
	form := url.Values{"username": {defaultAdminUser}, "password": {defaultAdminPass}}
	req = httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err = app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("expected login redirect, got %d", resp.StatusCode)
	}
	cookie := strings.Split(resp.Header.Get("Set-Cookie"), ";")[0]
	if cookie == "" {
		t.Fatal("expected session cookie")
	}

	// Generate Admin API Key
	req = httptest.NewRequest(http.MethodPost, "/account/admin-key/generate", nil)
	req.Header.Set("Cookie", cookie)
	resp, err = app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 generating admin key, got %d", resp.StatusCode)
	}

	// Create client organization via HTML form
	clientForm := url.Values{"name": {"Org A Diagnostic"}, "facilityId": {"ORG-A"}}
	req = httptest.NewRequest(http.MethodPost, "/clients", strings.NewReader(clientForm.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Cookie", cookie)
	resp, err = app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", resp.StatusCode)
	}

	var fac Facility
	if err := db.Where("facility_id = ?", "ORG-A").First(&fac).Error; err != nil {
		t.Fatalf("client ORG-A not persisted: %v", err)
	}

	// Logout clears session
	req = httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.Header.Set("Cookie", cookie)
	resp, err = app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/login" {
		t.Fatalf("expected redirect to /login on logout, got %d", resp.StatusCode)
	}
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", cookie)
	resp, err = app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/login" {
		t.Fatalf("expected invalidated session to redirect to /login, got %d", resp.StatusCode)
	}
}
