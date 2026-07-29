package database

import (
	"database/sql"
	"fmt"
	"path"
	"time"
)

func dataSourceName(configPath string, name string) string {
	if configPath != "" {
		return path.Join(configPath, name)
	}

	return name
}

// parseDBTime converts driver-dependent timestamp values into *time.Time.
// SQLite (modernc) often returns MAX(timestamp) as a Go-style string; Postgres
// typically returns time.Time. Both are supported.
func parseDBTime(v any) (*time.Time, error) {
	if v == nil {
		return nil, nil
	}

	switch t := v.(type) {
	case time.Time:
		if t.IsZero() {
			return nil, nil
		}
		tt := t
		return &tt, nil
	case *time.Time:
		if t == nil || t.IsZero() {
			return nil, nil
		}
		tt := *t
		return &tt, nil
	case []byte:
		return parseDBTimeString(string(t))
	case string:
		return parseDBTimeString(t)
	case sql.NullString:
		if !t.Valid {
			return nil, nil
		}
		return parseDBTimeString(t.String)
	case sql.NullTime:
		if !t.Valid {
			return nil, nil
		}
		tt := t.Time
		return &tt, nil
	default:
		return nil, fmt.Errorf("unsupported time type %T", v)
	}
}

func parseDBTimeString(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}

	layouts := []string{
		// modernc/sqlite MAX(created_at) / Go String() form
		"2006-01-02 15:04:05.999999999 -0700 MST",
		"2006-01-02 15:04:05.999999999 -0700",
		"2006-01-02 15:04:05 -0700 MST",
		"2006-01-02 15:04:05 -0700",
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
	}

	var lastErr error
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, s); err == nil {
			return &parsed, nil
		} else {
			lastErr = err
		}
	}
	return nil, fmt.Errorf("parseDBTimeString %q: %w", s, lastErr)
}

func toNullString(s string) sql.NullString {
	return sql.NullString{
		String: s,
		Valid:  s != "",
	}
}

func toNullInt32(s int32) sql.NullInt32 {
	return sql.NullInt32{
		Int32: s,
		Valid: s != 0,
	}
}
func toNullInt64(s int64) sql.NullInt64 {
	return sql.NullInt64{
		Int64: s,
		Valid: s != 0,
	}
}

func toNullFloat64(s float64) sql.NullFloat64 {
	return sql.NullFloat64{
		Float64: s,
		Valid:   s != 0,
	}
}
