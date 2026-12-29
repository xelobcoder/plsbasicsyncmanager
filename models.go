package main

import "time"

type AdminUser struct {
	ID           uint      `json:"id" gorm:"primaryKey;check:id = 1"`
	Username     string    `json:"username" gorm:"type:varchar(100);uniqueIndex;not null"`
	PasswordHash string    `json:"-" gorm:"column:password_hash;type:text;not null"`
	Role         string    `json:"role" gorm:"type:varchar(30);default:'superadmin'"`
	CreatedAt    time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt    time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

func (AdminUser) TableName() string {
	return "admin_users"
}

type AdminSession struct {
	TokenHash string    `gorm:"primaryKey;column:token_hash;type:varchar(64)"`
	UserID    uint      `gorm:"column:user_id;index;not null"`
	ExpiresAt time.Time `gorm:"column:expires_at;index;not null"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (AdminSession) TableName() string {
	return "admin_sessions"
}

type ManagerSetting struct {
	ID            uint      `gorm:"primaryKey;check:id = 1"`
	AdminKeyHash  string    `gorm:"column:admin_key_hash;type:varchar(64);default:''"`
	AdminKeyPref  string    `gorm:"column:admin_key_prefix;type:varchar(24);default:''"`
	EncryptionKey string    `gorm:"column:encryption_key;type:varchar(64);default:''"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

func (ManagerSetting) TableName() string {
	return "manager_settings"
}

type Facility struct {
	ID           uint       `json:"id" gorm:"primaryKey;autoIncrement"`
	FacilityID   string     `json:"facilityId" gorm:"column:facility_id;type:varchar(100);uniqueIndex;not null"`
	Name         string     `json:"name" gorm:"type:varchar(255);not null"`
	APIKeyHash   string     `json:"-" gorm:"column:api_key_hash;type:varchar(64);not null"`
	APIKeyEnc    string     `json:"-" gorm:"column:api_key_enc;type:text;default:''"`
	APIKeyPrefix string     `json:"apiKeyPrefix" gorm:"column:api_key_prefix;type:varchar(24);not null"`
	Active       bool       `json:"active" gorm:"default:true"`
	LastPushAt   *time.Time `json:"lastPushAt" gorm:"column:last_push_at"`
	LastPullAt   *time.Time `json:"lastPullAt" gorm:"column:last_pull_at"`
	CreatedAt    time.Time  `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt    time.Time  `json:"updatedAt" gorm:"column:updated_at"`
}

func (Facility) TableName() string {
	return "facilities"
}

type SyncedRecord struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	FacilityID string    `json:"facilityId" gorm:"column:facility_id;type:varchar(100);uniqueIndex:idx_fac_entity;index;not null"`
	EntityType string    `json:"entityType" gorm:"column:entity_type;type:varchar(64);uniqueIndex:idx_fac_entity;index;not null"`
	EntityID   string    `json:"entityId" gorm:"column:entity_id;type:varchar(128);uniqueIndex:idx_fac_entity;not null"`
	Operation  string    `json:"operation" gorm:"type:varchar(16);not null"`
	Payload    string    `json:"payload" gorm:"type:text;not null"`
	Version    int64     `json:"version" gorm:"default:1"`
	ChangeSeq  int64     `json:"changeSeq" gorm:"column:change_seq;index;not null"`
	UpdatedAt  time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

func (SyncedRecord) TableName() string {
	return "synced_records"
}

type ProcessedIdempotency struct {
	IdempotencyKey string    `json:"idempotencyKey" gorm:"column:idempotency_key;primaryKey;type:varchar(191)"`
	FacilityID     string    `json:"facilityId" gorm:"column:facility_id;type:varchar(100);index;not null"`
	Status         string    `json:"status" gorm:"type:varchar(20);not null"`
	CreatedAt      time.Time `json:"createdAt" gorm:"column:created_at"`
}

func (ProcessedIdempotency) TableName() string {
	return "processed_idempotency"
}

type SyncCounter struct {
	ID    uint  `gorm:"primaryKey;check:id = 1"`
	Value int64 `gorm:"not null;default:0"`
}

func (SyncCounter) TableName() string {
	return "sync_counters"
}
