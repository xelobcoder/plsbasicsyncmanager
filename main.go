package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	_ "modernc.org/sqlite"
)

const (
	sessionCookieName = "pls_sync_session"
	defaultAdminUser  = "admin"
	defaultAdminPass  = "PrimeSync@2026"
)

type PushItem struct {
	IdempotencyKey string          `json:"idempotencyKey"`
	EntityType     string          `json:"entityType"`
	EntityID       string          `json:"entityId"`
	Operation      string          `json:"operation"`
	Payload        json.RawMessage `json:"payload"`
	CreatedAt      time.Time       `json:"createdAt"`
}

type PushRequest struct {
	FacilityID string     `json:"facilityId"`
	Items      []PushItem `json:"items"`
}

type PushAck struct {
	IdempotencyKey string `json:"idempotencyKey"`
	Status         string `json:"status"`
	Error          string `json:"error,omitempty"`
	RemotePayload  string `json:"remotePayload,omitempty"`
}

type PushResponse struct {
	Results []PushAck `json:"results"`
}

type PullItem struct {
	EntityType string          `json:"entityType"`
	EntityID   string          `json:"entityId"`
	Operation  string          `json:"operation"`
	Payload    json.RawMessage `json:"payload"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}

type PullResponse struct {
	Items      []PullItem `json:"items"`
	NextCursor string     `json:"nextCursor"`
}

func generatePrefixedKey(prefix string) (plaintext, hash, shortPrefix string, err error) {
	raw := make([]byte, 24)
	if _, err = rand.Read(raw); err != nil {
		return "", "", "", err
	}
	plaintext = prefix + hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(plaintext))
	hash = hex.EncodeToString(sum[:])
	shortPrefix = plaintext[:min(len(plaintext), 18)] + "..."
	return plaintext, hash, shortPrefix, nil
}

func hashToken(key string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(key)))
	return hex.EncodeToString(sum[:])
}

func getEncryptionKey(db *gorm.DB) ([]byte, error) {
	var setting ManagerSetting
	if err := db.First(&setting, 1).Error; err != nil {
		return nil, err
	}
	if setting.EncryptionKey == "" {
		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			return nil, err
		}
		hexKey := hex.EncodeToString(raw)
		if err := db.Model(&ManagerSetting{}).Where("id = ?", 1).Update("encryption_key", hexKey).Error; err != nil {
			return nil, err
		}
		return raw, nil
	}
	return hex.DecodeString(setting.EncryptionKey)
}

func encryptSecret(db *gorm.DB, plaintext string) (string, error) {
	key, err := getEncryptionKey(db)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func decryptSecret(db *gorm.DB, encoded string) (string, error) {
	if encoded == "" {
		return "", errors.New("key was created before copy support; click Rotate Key once to save a copyable key")
	}
	key, err := getEncryptionKey(db)
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return "", errors.New("invalid encrypted key")
	}
	plain, err := gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}

func openDB() (*gorm.DB, error) {
	driver := strings.ToLower(strings.TrimSpace(os.Getenv("DB_DRIVER")))
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))

	switch driver {
	case "mysql":
		if dsn == "" {
			return nil, errors.New("DATABASE_URL is required when DB_DRIVER=mysql")
		}
		return gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger:  logger.Default.LogMode(logger.Silent),
			NowFunc: func() time.Time { return time.Now().UTC() },
		})
	default:
		if dsn == "" {
			dsn = filepath.Join(".", "data", "pls-sync-manager.sqlite")
		}
		absPath, err := filepath.Abs(dsn)
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(absPath), 0700); err != nil {
			return nil, err
		}
		uriPath := filepath.ToSlash(absPath)
		if filepath.VolumeName(absPath) != "" {
			uriPath = "/" + uriPath
		}
		fileURL := url.URL{Scheme: "file", Path: uriPath}
		q := url.Values{}
		q.Set("_txlock", "immediate")
		q.Add("_pragma", "busy_timeout(10000)")
		q.Add("_pragma", "journal_mode(WAL)")
		fileURL.RawQuery = q.Encode()
		conn, err := sql.Open("sqlite", fileURL.String())
		if err != nil {
			return nil, err
		}
		conn.SetMaxOpenConns(1)
		return gorm.Open(sqlite.Dialector{DriverName: "sqlite", Conn: conn}, &gorm.Config{
			Logger:  logger.Default.LogMode(logger.Silent),
			NowFunc: func() time.Time { return time.Now().UTC() },
		})
	}
}

func migrateDB(db *gorm.DB) error {
	if err := db.AutoMigrate(&AdminUser{}, &AdminSession{}, &ManagerSetting{}, &Facility{}, &SyncedRecord{}, &ProcessedIdempotency{}, &SyncCounter{}); err != nil {
		return err
	}
	var count int64
	db.Model(&SyncCounter{}).Where("id = ?", 1).Count(&count)
	if count == 0 {
		if err := db.Create(&SyncCounter{ID: 1, Value: 0}).Error; err != nil {
			return err
		}
	}
	var settingsCount int64
	db.Model(&ManagerSetting{}).Where("id = ?", 1).Count(&settingsCount)
	if settingsCount == 0 {
		if err := db.Create(&ManagerSetting{ID: 1, UpdatedAt: time.Now().UTC()}).Error; err != nil {
			return err
		}
	}
	return seedSuperAdmin(db)
}

func seedSuperAdmin(db *gorm.DB) error {
	var count int64
	db.Model(&AdminUser{}).Count(&count)
	if count > 0 {
		return nil
	}
	username := strings.TrimSpace(os.Getenv("SUPER_ADMIN_USER"))
	if username == "" {
		username = defaultAdminUser
	}
	password := os.Getenv("SUPER_ADMIN_PASS")
	if password == "" {
		password = defaultAdminPass
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	user := AdminUser{
		ID:           1,
		Username:     username,
		PasswordHash: string(hash),
		Role:         "superadmin",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := db.Create(&user).Error; err != nil {
		return err
	}
	log.Printf("Seeded single Super Admin account: username=%s (change the default password after first login)", username)
	return nil
}

func nextChangeSeq(tx *gorm.DB) (int64, error) {
	if err := tx.Model(&SyncCounter{}).Where("id = ?", 1).UpdateColumn("value", gorm.Expr("value + 1")).Error; err != nil {
		return 0, err
	}
	var counter SyncCounter
	if err := tx.First(&counter, 1).Error; err != nil {
		return 0, err
	}
	return counter.Value, nil
}

func extractBearer(header string) string {
	parts := strings.Fields(strings.TrimSpace(header))
	if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
		return strings.TrimSpace(parts[1])
	}
	return ""
}

func extractResultStatus(raw json.RawMessage) string {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return ""
	}
	if v, ok := m["status"].(string); ok {
		return strings.ToLower(strings.TrimSpace(v))
	}
	return ""
}

func loadDashboardData(db *gorm.DB, c *fiber.Ctx, user *AdminUser) PageData {
	// Parse pagination & filter query parameters for clients list.
	page := c.QueryInt("page", 1)
	if page < 1 {
		page = 1
	}
	limit := c.QueryInt("limit", 20)
	if limit < 1 || limit > 100 {
		limit = 20
	}
	queryText := strings.TrimSpace(c.Query("q"))
	statusFilter := strings.ToLower(strings.TrimSpace(c.Query("status", "all")))
	if statusFilter != "active" && statusFilter != "inactive" {
		statusFilter = "all"
	}

	var totalClients, activeClients, totalRecords int64
	db.Model(&Facility{}).Count(&totalClients)
	db.Model(&Facility{}).Where("active = ?", true).Count(&activeClients)
	db.Model(&SyncedRecord{}).Count(&totalRecords)

	q := db.Model(&Facility{})
	if queryText != "" {
		like := "%" + strings.ToLower(queryText) + "%"
		q = q.Where("LOWER(facility_id) LIKE ? OR LOWER(name) LIKE ?", like, like)
	}
	if statusFilter == "active" {
		q = q.Where("active = ?", true)
	} else if statusFilter == "inactive" {
		q = q.Where("active = ?", false)
	}

	var filteredTotal int64
	q.Count(&filteredTotal)
	totalPages := int((filteredTotal + int64(limit) - 1) / int64(limit))
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	var facilities []Facility
	_ = q.Order("id DESC").Offset((page - 1) * limit).Limit(limit).Find(&facilities).Error

	// Fetch record counts for the current page in ONE grouped query (no N+1).
	counts := make(map[string]int64, len(facilities))
	if len(facilities) > 0 {
		ids := make([]string, 0, len(facilities))
		for _, f := range facilities {
			ids = append(ids, f.FacilityID)
		}
		var grouped []struct {
			FacilityID string `gorm:"column:facility_id"`
			Cnt        int64  `gorm:"column:cnt"`
		}
		db.Model(&SyncedRecord{}).
			Select("facility_id, COUNT(*) as cnt").
			Where("facility_id IN ?", ids).
			Group("facility_id").
			Scan(&grouped)
		for _, g := range grouped {
			counts[g.FacilityID] = g.Cnt
		}
	}

	views := make([]FacilityView, 0, len(facilities))
	for _, f := range facilities {
		views = append(views, FacilityView{Facility: f, RecordCount: counts[f.FacilityID]})
	}

	var setting ManagerSetting
	_ = db.First(&setting, 1).Error
	username := defaultAdminUser
	if user != nil {
		username = user.Username
	}
	return PageData{
		Username:         username,
		AdminKeyPrefix:   setting.AdminKeyPref,
		TotalClients:     totalClients,
		ActiveClients:    activeClients,
		TotalRecords:     totalRecords,
		Facilities:       views,
		ClientPage:       page,
		ClientLimit:      limit,
		ClientTotal:      filteredTotal,
		ClientTotalPages: totalPages,
		ClientQuery:      queryText,
		ClientStatus:     statusFilter,
		ServerOrigin:     c.BaseURL(),
	}
}

func sendHTML(c *fiber.Ctx, status int, data PageData, tmplName string) error {
	var buf bytes.Buffer
	var err error
	if tmplName == "login" {
		err = loginTmpl.Execute(&buf, data)
	} else {
		err = dashboardTmpl.Execute(&buf, data)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Template error")
	}
	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Status(status).Send(buf.Bytes())
}

func buildApp(db *gorm.DB, envAdminKey string) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(cors.New())

	currentSessionUser := func(c *fiber.Ctx) *AdminUser {
		raw := c.Cookies(sessionCookieName)
		if raw == "" {
			return nil
		}
		var sess AdminSession
		if err := db.Where("token_hash = ? AND expires_at > ?", hashToken(raw), time.Now().UTC()).First(&sess).Error; err != nil {
			return nil
		}
		var user AdminUser
		if err := db.First(&user, sess.UserID).Error; err != nil {
			return nil
		}
		return &user
	}

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "time": time.Now().UTC()})
	})

	// --- Super Admin Login / Logout ---
	app.Get("/login", func(c *fiber.Ctx) error {
		if currentSessionUser(c) != nil {
			return c.Redirect("/")
		}
		return sendHTML(c, fiber.StatusOK, PageData{}, "login")
	})

	app.Post("/login", func(c *fiber.Ctx) error {
		username := strings.TrimSpace(c.FormValue("username"))
		password := c.FormValue("password")
		var user AdminUser
		if err := db.Where("username = ?", username).First(&user).Error; err != nil {
			return sendHTML(c, fiber.StatusUnauthorized, PageData{Error: "Invalid username or password."}, "login")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
			return sendHTML(c, fiber.StatusUnauthorized, PageData{Error: "Invalid username or password."}, "login")
		}
		rawBytes := make([]byte, 32)
		if _, err := rand.Read(rawBytes); err != nil {
			return sendHTML(c, fiber.StatusInternalServerError, PageData{Error: "Unable to create session."}, "login")
		}
		rawToken := hex.EncodeToString(rawBytes)
		now := time.Now().UTC()
		expires := now.Add(24 * time.Hour)
		if err := db.Create(&AdminSession{
			TokenHash: hashToken(rawToken),
			UserID:    user.ID,
			ExpiresAt: expires,
			CreatedAt: now,
		}).Error; err != nil {
			return sendHTML(c, fiber.StatusInternalServerError, PageData{Error: "Unable to save session."}, "login")
		}
		c.Cookie(&fiber.Cookie{
			Name:     sessionCookieName,
			Value:    rawToken,
			HTTPOnly: true,
			Secure:   c.Protocol() == "https",
			SameSite: "Lax",
			Expires:  expires,
		})
		return c.Redirect("/")
	})

	app.Post("/logout", func(c *fiber.Ctx) error {
		if raw := c.Cookies(sessionCookieName); raw != "" {
			_ = db.Where("token_hash = ?", hashToken(raw)).Delete(&AdminSession{}).Error
		}
		c.Cookie(&fiber.Cookie{
			Name:     sessionCookieName,
			Value:    "",
			HTTPOnly: true,
			Expires:  time.Now().Add(-time.Hour),
		})
		return c.Redirect("/login")
	})

	guiAuth := func(c *fiber.Ctx) error {
		user := currentSessionUser(c)
		if user == nil {
			return c.Redirect("/login")
		}
		c.Locals("adminUser", user)
		return c.Next()
	}

	// --- Authenticated Super Admin GUI ---
	app.Get("/", guiAuth, func(c *fiber.Ctx) error {
		user := c.Locals("adminUser").(*AdminUser)
		return sendHTML(c, fiber.StatusOK, loadDashboardData(db, c, user), "dashboard")
	})

	app.Post("/account/admin-key/generate", guiAuth, func(c *fiber.Ctx) error {
		user := c.Locals("adminUser").(*AdminUser)
		plainKey, keyHash, prefix, err := generatePrefixedKey("pls_admin_")
		if err != nil {
			data := loadDashboardData(db, c, user)
			data.Error = "Failed to generate Admin API Key."
			return sendHTML(c, fiber.StatusInternalServerError, data, "dashboard")
		}
		_ = db.Model(&ManagerSetting{}).Where("id = ?", 1).Updates(map[string]any{
			"admin_key_hash":   keyHash,
			"admin_key_prefix": prefix,
			"updated_at":       time.Now().UTC(),
		}).Error
		data := loadDashboardData(db, c, user)
		data.CreatedKey = plainKey
		data.CreatedLabel = "Admin API Key"
		return sendHTML(c, fiber.StatusOK, data, "dashboard")
	})

	app.Post("/account/password", guiAuth, func(c *fiber.Ctx) error {
		user := c.Locals("adminUser").(*AdminUser)
		current := c.FormValue("currentPassword")
		next := c.FormValue("newPassword")
		if len(next) < 8 {
			data := loadDashboardData(db, c, user)
			data.Error = "New password must be at least 8 characters."
			return sendHTML(c, fiber.StatusBadRequest, data, "dashboard")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(current)); err != nil {
			data := loadDashboardData(db, c, user)
			data.Error = "Current password is incorrect."
			return sendHTML(c, fiber.StatusUnauthorized, data, "dashboard")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
		if err != nil {
			data := loadDashboardData(db, c, user)
			data.Error = "Unable to update password."
			return sendHTML(c, fiber.StatusInternalServerError, data, "dashboard")
		}
		_ = db.Model(user).Updates(map[string]any{"password_hash": string(hash), "updated_at": time.Now().UTC()}).Error
		data := loadDashboardData(db, c, user)
		data.Notice = "Super Admin password updated successfully."
		return sendHTML(c, fiber.StatusOK, data, "dashboard")
	})

	app.Post("/clients", guiAuth, func(c *fiber.Ctx) error {
		user := c.Locals("adminUser").(*AdminUser)
		name := strings.TrimSpace(c.FormValue("name"))
		facilityID := strings.TrimSpace(c.FormValue("facilityId"))
		if name == "" {
			data := loadDashboardData(db, c, user)
			data.Error = "Organization name is required."
			return sendHTML(c, fiber.StatusBadRequest, data, "dashboard")
		}
		if facilityID == "" {
			facilityID = "FAC-" + strings.ToUpper(uuid.NewString()[:8])
		}
		plainKey, keyHash, prefix, err := generatePrefixedKey("pls_sync_")
		if err != nil {
			data := loadDashboardData(db, c, user)
			data.Error = "Failed to generate API key."
			return sendHTML(c, fiber.StatusInternalServerError, data, "dashboard")
		}
		encKey, _ := encryptSecret(db, plainKey)
		now := time.Now().UTC()
		fac := Facility{
			FacilityID:   facilityID,
			Name:         name,
			APIKeyHash:   keyHash,
			APIKeyEnc:    encKey,
			APIKeyPrefix: prefix,
			Active:       true,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := db.Create(&fac).Error; err != nil {
			data := loadDashboardData(db, c, user)
			data.Error = fmt.Sprintf("Facility ID %q already exists.", facilityID)
			return sendHTML(c, fiber.StatusConflict, data, "dashboard")
		}
		data := loadDashboardData(db, c, user)
		data.CreatedKey = plainKey
		data.CreatedLabel = "Client Sync API Key"
		data.CreatedID = fac.FacilityID
		data.CreatedName = fac.Name
		return sendHTML(c, fiber.StatusCreated, data, "dashboard")
	})

	app.Post("/clients/:facilityId/rotate-key", guiAuth, func(c *fiber.Ctx) error {
		user := c.Locals("adminUser").(*AdminUser)
		facilityID := strings.TrimSpace(c.Params("facilityId"))
		var fac Facility
		if err := db.Where("facility_id = ?", facilityID).First(&fac).Error; err != nil {
			data := loadDashboardData(db, c, user)
			data.Error = "Client not found."
			return sendHTML(c, fiber.StatusNotFound, data, "dashboard")
		}
		plainKey, keyHash, prefix, err := generatePrefixedKey("pls_sync_")
		if err != nil {
			data := loadDashboardData(db, c, user)
			data.Error = "Failed to rotate API key."
			return sendHTML(c, fiber.StatusInternalServerError, data, "dashboard")
		}
		encKey, _ := encryptSecret(db, plainKey)
		_ = db.Model(&fac).Updates(map[string]any{
			"api_key_hash":   keyHash,
			"api_key_enc":    encKey,
			"api_key_prefix": prefix,
			"updated_at":     time.Now().UTC(),
		}).Error
		data := loadDashboardData(db, c, user)
		data.CreatedKey = plainKey
		data.CreatedLabel = "Client Sync API Key"
		data.CreatedID = fac.FacilityID
		data.CreatedName = fac.Name
		data.Notice = fmt.Sprintf("API key rotated for %s. The old key is now revoked.", fac.Name)
		return sendHTML(c, fiber.StatusOK, data, "dashboard")
	})

	app.Post("/clients/:facilityId/toggle-status", guiAuth, func(c *fiber.Ctx) error {
		facilityID := strings.TrimSpace(c.Params("facilityId"))
		var fac Facility
		if err := db.Where("facility_id = ?", facilityID).First(&fac).Error; err != nil {
			return c.Redirect("/")
		}
		_ = db.Model(&fac).Updates(map[string]any{
			"active":     !fac.Active,
			"updated_at": time.Now().UTC(),
		}).Error
		return c.Redirect("/")
	})

	app.Get("/clients/:facilityId/api-key", guiAuth, func(c *fiber.Ctx) error {
		facilityID := strings.TrimSpace(c.Params("facilityId"))
		var fac Facility
		if err := db.Where("LOWER(facility_id) = LOWER(?)", facilityID).First(&fac).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Client not found"})
		}
		plain, err := decryptSecret(db, fac.APIKeyEnc)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"apiKey": plain})
	})

	app.Get("/clients/:facilityId/records", guiAuth, func(c *fiber.Ctx) error {
		user := c.Locals("adminUser").(*AdminUser)
		facilityID := strings.TrimSpace(c.Params("facilityId"))
		var fac Facility
		if err := db.Where("LOWER(facility_id) = LOWER(?)", facilityID).First(&fac).Error; err != nil {
			return c.Redirect("/")
		}
		recPage := c.QueryInt("page", 1)
		if recPage < 1 {
			recPage = 1
		}
		recLimit := c.QueryInt("limit", 25)
		if recLimit < 1 || recLimit > 100 {
			recLimit = 25
		}
		entityType := strings.TrimSpace(c.Query("entityType"))

		rq := db.Model(&SyncedRecord{}).Where("facility_id = ?", fac.FacilityID)
		if entityType != "" {
			rq = rq.Where("entity_type = ?", entityType)
		}
		var recTotal int64
		rq.Count(&recTotal)
		recTotalPages := int((recTotal + int64(recLimit) - 1) / int64(recLimit))
		if recTotalPages < 1 {
			recTotalPages = 1
		}
		if recPage > recTotalPages {
			recPage = recTotalPages
		}
		var records []SyncedRecord
		_ = rq.Order("change_seq DESC").Offset((recPage - 1) * recLimit).Limit(recLimit).Find(&records).Error

		var entityTypes []string
		db.Model(&SyncedRecord{}).Where("facility_id = ?", fac.FacilityID).Distinct("entity_type").Order("entity_type ASC").Pluck("entity_type", &entityTypes)

		data := loadDashboardData(db, c, user)
		data.SelectedFac = &fac
		data.Records = records
		data.RecordPage = recPage
		data.RecordLimit = recLimit
		data.RecordTotal = recTotal
		data.RecordTotalPages = recTotalPages
		data.RecordEntityType = entityType
		data.EntityTypes = entityTypes
		return sendHTML(c, fiber.StatusOK, data, "dashboard")
	})

	// --- Admin JSON API (accepts DB-generated Admin API Key OR env ADMIN_API_KEY) ---
	adminAuth := func(c *fiber.Ctx) error {
		provided := strings.TrimSpace(c.Get("X-Admin-Key"))
		if provided == "" {
			provided = extractBearer(c.Get("Authorization"))
		}
		if provided == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing admin API key"})
		}
		providedHash := hashToken(provided)
		var setting ManagerSetting
		_ = db.First(&setting, 1).Error
		if setting.AdminKeyHash != "" && subtle.ConstantTimeCompare([]byte(providedHash), []byte(setting.AdminKeyHash)) == 1 {
			return c.Next()
		}
		if envAdminKey != "" && subtle.ConstantTimeCompare([]byte(provided), []byte(envAdminKey)) == 1 {
			return c.Next()
		}
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid admin API key"})
	}

	admin := app.Group("/api/v1/admin", adminAuth)
	admin.Post("/facilities", func(c *fiber.Ctx) error {
		var body struct {
			FacilityID string `json:"facilityId"`
			Name       string `json:"name"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
		}
		name := strings.TrimSpace(body.Name)
		if name == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Facility name is required"})
		}
		facilityID := strings.TrimSpace(body.FacilityID)
		if facilityID == "" {
			facilityID = "FAC-" + strings.ToUpper(uuid.NewString()[:8])
		}
		plainKey, keyHash, prefix, err := generatePrefixedKey("pls_sync_")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Unable to generate API key"})
		}
		encKey, _ := encryptSecret(db, plainKey)
		now := time.Now().UTC()
		fac := Facility{
			FacilityID:   facilityID,
			Name:         name,
			APIKeyHash:   keyHash,
			APIKeyEnc:    encKey,
			APIKeyPrefix: prefix,
			Active:       true,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := db.Create(&fac).Error; err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Facility ID already exists"})
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"facility": fac, "apiKey": plainKey})
	})

	admin.Get("/facilities", func(c *fiber.Ctx) error {
		page := c.QueryInt("page", 1)
		if page < 1 {
			page = 1
		}
		limit := c.QueryInt("limit", 50)
		if limit < 1 || limit > 200 {
			limit = 50
		}
		var total int64
		db.Model(&Facility{}).Count(&total)
		var facilities []Facility
		_ = db.Order("id DESC").Offset((page - 1) * limit).Limit(limit).Find(&facilities).Error
		totalPages := int((total + int64(limit) - 1) / int64(limit))
		if totalPages < 1 {
			totalPages = 1
		}
		return c.JSON(fiber.Map{
			"data":       facilities,
			"total":      total,
			"page":       page,
			"limit":      limit,
			"totalPages": totalPages,
		})
	})

	// --- Device Sync API ---
	facilityAuth := func(c *fiber.Ctx) error {
		token := extractBearer(c.Get("Authorization"))
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing bearer API key"})
		}
		facilityID := strings.TrimSpace(c.Get("X-Facility-ID"))
		if facilityID == "" {
			facilityID = strings.TrimSpace(c.Query("facilityId"))
		}
		if facilityID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing X-Facility-ID header"})
		}
		var fac Facility
		if err := db.Where("LOWER(facility_id) = LOWER(?)", facilityID).First(&fac).Error; err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": fmt.Sprintf("Unknown facility ID: %q", facilityID)})
		}
		if !fac.Active {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Facility is deactivated"})
		}
		if subtle.ConstantTimeCompare([]byte(hashToken(token)), []byte(fac.APIKeyHash)) != 1 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid facility API key"})
		}
		c.Locals("facilityId", fac.FacilityID)
		return c.Next()
	}

	syncGroup := app.Group("/api/v1/sync", facilityAuth)

	syncGroup.Post("/push", func(c *fiber.Ctx) error {
		facilityID := c.Locals("facilityId").(string)
		var req PushRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid push payload"})
		}
		if req.FacilityID != "" && req.FacilityID != facilityID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Facility ID mismatch"})
		}

		acks := make([]PushAck, 0, len(req.Items))
		for _, item := range req.Items {
			if item.IdempotencyKey == "" || item.EntityType == "" || item.EntityID == "" {
				acks = append(acks, PushAck{IdempotencyKey: item.IdempotencyKey, Status: "failed", Error: "Missing required fields"})
				continue
			}

			var ack PushAck
			err := db.Transaction(func(tx *gorm.DB) error {
				var seen ProcessedIdempotency
				if qErr := tx.Where("idempotency_key = ? AND facility_id = ?", item.IdempotencyKey, facilityID).First(&seen).Error; qErr == nil {
					ack = PushAck{IdempotencyKey: item.IdempotencyKey, Status: seen.Status}
					return nil
				}

				var existing SyncedRecord
				findErr := tx.Where("facility_id = ? AND entity_type = ? AND entity_id = ?", facilityID, item.EntityType, item.EntityID).First(&existing).Error
				if findErr == nil && item.EntityType == "test_results" && item.Operation == "upsert" {
					if extractResultStatus(json.RawMessage(existing.Payload)) == "validated" && extractResultStatus(item.Payload) != "validated" {
						ack = PushAck{
							IdempotencyKey: item.IdempotencyKey,
							Status:         "conflict",
							Error:          "Cloud record is already validated",
							RemotePayload:  existing.Payload,
						}
						return tx.Create(&ProcessedIdempotency{
							IdempotencyKey: item.IdempotencyKey,
							FacilityID:     facilityID,
							Status:         "conflict",
							CreatedAt:      time.Now().UTC(),
						}).Error
					}
				}

				seq, seqErr := nextChangeSeq(tx)
				if seqErr != nil {
					return seqErr
				}
				now := time.Now().UTC()
				if errors.Is(findErr, gorm.ErrRecordNotFound) {
					if err := tx.Create(&SyncedRecord{
						FacilityID: facilityID,
						EntityType: item.EntityType,
						EntityID:   item.EntityID,
						Operation:  item.Operation,
						Payload:    string(item.Payload),
						Version:    1,
						ChangeSeq:  seq,
						UpdatedAt:  now,
					}).Error; err != nil {
						return err
					}
				} else if findErr != nil {
					return findErr
				} else {
					if err := tx.Model(&existing).Updates(map[string]any{
						"operation":  item.Operation,
						"payload":    string(item.Payload),
						"version":    existing.Version + 1,
						"change_seq": seq,
						"updated_at": now,
					}).Error; err != nil {
						return err
					}
				}

				if err := tx.Create(&ProcessedIdempotency{
					IdempotencyKey: item.IdempotencyKey,
					FacilityID:     facilityID,
					Status:         "synced",
					CreatedAt:      now,
				}).Error; err != nil {
					return err
				}
				ack = PushAck{IdempotencyKey: item.IdempotencyKey, Status: "synced"}
				return nil
			})
			if err != nil {
				acks = append(acks, PushAck{IdempotencyKey: item.IdempotencyKey, Status: "failed", Error: err.Error()})
			} else {
				acks = append(acks, ack)
			}
		}

		now := time.Now().UTC()
		_ = db.Model(&Facility{}).Where("facility_id = ?", facilityID).Update("last_push_at", now).Error
		return c.JSON(PushResponse{Results: acks})
	})

	syncGroup.Get("/pull", func(c *fiber.Ctx) error {
		facilityID := c.Locals("facilityId").(string)
		cursorStr := strings.TrimSpace(c.Query("cursor", "0"))
		var cursor int64
		if cursorStr != "" {
			if parsed, err := strconv.ParseInt(cursorStr, 10, 64); err == nil && parsed >= 0 {
				cursor = parsed
			}
		}
		limit := c.QueryInt("limit", 200)
		if limit < 1 || limit > 500 {
			limit = 200
		}

		var records []SyncedRecord
		if err := db.Where("facility_id = ? AND change_seq > ?", facilityID, cursor).
			Order("change_seq ASC").
			Limit(limit).
			Find(&records).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Unable to pull records"})
		}

		items := make([]PullItem, 0, len(records))
		nextCursor := cursor
		for _, rec := range records {
			items = append(items, PullItem{
				EntityType: rec.EntityType,
				EntityID:   rec.EntityID,
				Operation:  rec.Operation,
				Payload:    json.RawMessage(rec.Payload),
				UpdatedAt:  rec.UpdatedAt,
			})
			if rec.ChangeSeq > nextCursor {
				nextCursor = rec.ChangeSeq
			}
		}

		now := time.Now().UTC()
		_ = db.Model(&Facility{}).Where("facility_id = ?", facilityID).Update("last_pull_at", now).Error
		return c.JSON(PullResponse{
			Items:      items,
			NextCursor: strconv.FormatInt(nextCursor, 10),
		})
	})

	return app
}

func main() {
	loadDotEnv(".env")
	db, err := openDB()
	if err != nil {
		log.Fatal("Failed to open sync manager database:", err)
	}
	if err := migrateDB(db); err != nil {
		log.Fatal("Failed to migrate sync manager database:", err)
	}
	envAdminKey := strings.TrimSpace(os.Getenv("ADMIN_API_KEY"))
	addr := strings.TrimSpace(os.Getenv("SYNC_LISTEN"))
	if addr == "" {
		addr = ":2156"
	}
	app := buildApp(db, envAdminKey)
	fmt.Printf("PLS_SYNC_MANAGER_READY http://%s\n", addr)
	log.Fatal(app.Listen(addr))
}
