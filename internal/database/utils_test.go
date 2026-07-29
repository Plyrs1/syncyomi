package database

import (
	"database/sql"
	"testing"
	"time"
)

func TestParseDBTime(t *testing.T) {
	// Exact form reported by modernc/sqlite for MAX(created_at)
	sqliteMax := "2026-07-29 12:42:00.927680204 +0000 UTC"
	got, err := parseDBTime(sqliteMax)
	if err != nil {
		t.Fatalf("parseDBTime(sqlite max) error: %v", err)
	}
	if got == nil {
		t.Fatal("parseDBTime(sqlite max) = nil, want time")
	}
	if got.Year() != 2026 || got.Month() != 7 || got.Day() != 29 {
		t.Errorf("parseDBTime(sqlite max) date = %v", got)
	}
	if got.Hour() != 12 || got.Minute() != 42 {
		t.Errorf("parseDBTime(sqlite max) clock = %v", got)
	}

	rfc := "2026-07-29T12:42:00Z"
	got, err = parseDBTime(rfc)
	if err != nil || got == nil {
		t.Fatalf("parseDBTime(rfc3339) = %v, %v", got, err)
	}

	now := time.Date(2026, 7, 29, 12, 0, 0, 0, time.UTC)
	got, err = parseDBTime(now)
	if err != nil || got == nil || !got.Equal(now) {
		t.Fatalf("parseDBTime(time.Time) = %v, %v want %v", got, err, now)
	}

	got, err = parseDBTime(sql.NullString{String: sqliteMax, Valid: true})
	if err != nil || got == nil {
		t.Fatalf("parseDBTime(NullString) = %v, %v", got, err)
	}

	got, err = parseDBTime(nil)
	if err != nil || got != nil {
		t.Fatalf("parseDBTime(nil) = %v, %v want nil,nil", got, err)
	}

	got, err = parseDBTime(sql.NullString{Valid: false})
	if err != nil || got != nil {
		t.Fatalf("parseDBTime(invalid NullString) = %v, %v want nil,nil", got, err)
	}
}

// The toNull* helpers all treat the zero value as SQL NULL.

func TestToNullString(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		want      string
		wantValid bool
	}{
		{name: "empty is null", in: "", want: "", wantValid: false},
		{name: "value is valid", in: "syncyomi", want: "syncyomi", wantValid: true},
		{name: "whitespace is valid", in: " ", want: " ", wantValid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toNullString(tt.in)
			if got.String != tt.want || got.Valid != tt.wantValid {
				t.Errorf("toNullString(%q) = {String: %q, Valid: %v}, want {String: %q, Valid: %v}",
					tt.in, got.String, got.Valid, tt.want, tt.wantValid)
			}
		})
	}
}

func TestToNullInt32(t *testing.T) {
	tests := []struct {
		name      string
		in        int32
		wantValid bool
	}{
		{name: "zero is null", in: 0, wantValid: false},
		{name: "positive is valid", in: 42, wantValid: true},
		{name: "negative is valid", in: -1, wantValid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toNullInt32(tt.in)
			if got.Int32 != tt.in || got.Valid != tt.wantValid {
				t.Errorf("toNullInt32(%d) = {Int32: %d, Valid: %v}, want {Int32: %d, Valid: %v}",
					tt.in, got.Int32, got.Valid, tt.in, tt.wantValid)
			}
		})
	}
}

func TestToNullInt64(t *testing.T) {
	tests := []struct {
		name      string
		in        int64
		wantValid bool
	}{
		{name: "zero is null", in: 0, wantValid: false},
		{name: "positive is valid", in: 9000000000, wantValid: true},
		{name: "negative is valid", in: -1, wantValid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toNullInt64(tt.in)
			if got.Int64 != tt.in || got.Valid != tt.wantValid {
				t.Errorf("toNullInt64(%d) = {Int64: %d, Valid: %v}, want {Int64: %d, Valid: %v}",
					tt.in, got.Int64, got.Valid, tt.in, tt.wantValid)
			}
		})
	}
}

func TestToNullFloat64(t *testing.T) {
	tests := []struct {
		name      string
		in        float64
		wantValid bool
	}{
		{name: "zero is null", in: 0, wantValid: false},
		{name: "positive is valid", in: 1.5, wantValid: true},
		{name: "negative is valid", in: -1.5, wantValid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toNullFloat64(tt.in)
			if got.Float64 != tt.in || got.Valid != tt.wantValid {
				t.Errorf("toNullFloat64(%v) = {Float64: %v, Valid: %v}, want {Float64: %v, Valid: %v}",
					tt.in, got.Float64, got.Valid, tt.in, tt.wantValid)
			}
		})
	}
}

func TestDataSourceName(t *testing.T) {
	tests := []struct {
		name       string
		configPath string
		dbName     string
		want       string
	}{
		{
			name:       "default",
			configPath: "",
			dbName:     "syncyomi.db",
			want:       "syncyomi.db",
		},
		{
			name:       "path_1",
			configPath: "/config",
			dbName:     "syncyomi.db",
			want:       "/config/syncyomi.db",
		},
		{
			name:       "path_2",
			configPath: "/config/",
			dbName:     "syncyomi.db",
			want:       "/config/syncyomi.db",
		},
		{
			name:       "path_3",
			configPath: "/config//",
			dbName:     "syncyomi.db",
			want:       "/config/syncyomi.db",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dataSourceName(tt.configPath, tt.dbName)
			if got != tt.want {
				t.Errorf("dataSourceName() = %q, want %q", got, tt.want)
			}
		})
	}
}
