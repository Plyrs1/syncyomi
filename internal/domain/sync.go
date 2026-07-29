package domain

import (
	"context"
	"time"
)

// Directions
const (
	SyncDirectionPull = "pull"
	SyncDirectionPush = "push"
)

// Results
const (
	SyncHistoryResultSuccess     = "success"
	SyncHistoryResultNotModified = "not_modified"
	SyncHistoryResultConflict    = "conflict"
	SyncHistoryResultNotFound    = "not_found"
	SyncHistoryResultError       = "error"
)

type SyncHistoryEntry struct {
	ID          int64     `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	Direction   string    `json:"direction"` // pull|push
	APIKeyName  string    `json:"api_key_name"`
	Result      string    `json:"result"`
	StatusCode  int       `json:"status_code"`
	SizeBytes   int64     `json:"size_bytes"`
	DurationMs  int64     `json:"duration_ms"`
	ClientIP    string    `json:"client_ip,omitempty"`
	UserAgent   string    `json:"user_agent,omitempty"`
	DeviceName  string    `json:"device_name,omitempty"`
	Error       string    `json:"error,omitempty"`
	ETagResult  string    `json:"etag_result,omitempty"` // none|matched|mismatch|updated
}

type SyncHistoryQueryParams struct {
	From       *time.Time
	To         *time.Time
	Direction  string // optional pull|push
	APIKeyName string
	Result     string
	Limit      int // default 50, max 200
	Offset     int
}

type SyncHistoryStats struct {
	TotalPulls   int64                 `json:"total_pulls"`
	TotalPushes  int64                 `json:"total_pushes"`
	Success      int64                 `json:"success"`
	NotModified  int64                 `json:"not_modified"`
	Failures     int64                 `json:"failures"` // result=error
	Conflicts    int64                 `json:"conflicts"`
	BytesPulled  int64                 `json:"bytes_pulled"`
	BytesPushed  int64                 `json:"bytes_pushed"`
	LastActivity *time.Time            `json:"last_activity,omitempty"`
	ByKey        []SyncHistoryKeyStats `json:"by_key"`
}

type SyncHistoryKeyStats struct {
	APIKeyName   string     `json:"api_key_name"`
	Pulls        int64      `json:"pulls"`
	Pushes       int64      `json:"pushes"`
	Success      int64      `json:"success"`
	NotModified  int64      `json:"not_modified"`
	Failures     int64      `json:"failures"`
	Conflicts    int64      `json:"conflicts"`
	BytesPulled  int64      `json:"bytes_pulled"`
	BytesPushed  int64      `json:"bytes_pushed"`
	LastActivity *time.Time `json:"last_activity,omitempty"`
}

type SyncHistoryRepo interface {
	Store(ctx context.Context, entry *SyncHistoryEntry) error
	List(ctx context.Context, params SyncHistoryQueryParams) ([]SyncHistoryEntry, int, error) // items + total count
	Stats(ctx context.Context, params SyncHistoryQueryParams) (*SyncHistoryStats, error) // use From/To/APIKeyName/Direction filters; ignore Limit/Offset
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
}

type SyncRepo interface {
	// Get etag of sync data.
	// For avoid memory usage, only the etag will be returned.
	GetSyncDataETag(ctx context.Context, apiKey string) (*string, error)
	// Get sync data and etag
	GetSyncDataAndETag(ctx context.Context, apiKey string) ([]byte, *string, error)
	// Create or replace sync data, returns the new etag.
	SetSyncData(ctx context.Context, apiKey string, data []byte) (*string, error)
	// Replace sync data only if the etag matches,
	// returns the new etag if updated, or nil if not.
	SetSyncDataIfMatch(ctx context.Context, apiKey string, etag string, data []byte) (*string, error)
}
