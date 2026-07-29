package database

import (
	"context"
	"database/sql"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/SyncYomi/SyncYomi/internal/domain"
	"github.com/SyncYomi/SyncYomi/internal/logger"
	"github.com/SyncYomi/SyncYomi/pkg/errors"
	"github.com/rs/zerolog"
)

type SyncHistoryRepo struct {
	log zerolog.Logger
	db  *DB
}

func NewSyncHistoryRepo(log logger.Logger, db *DB) domain.SyncHistoryRepo {
	return &SyncHistoryRepo{
		log: log.With().Str("repo", "sync_history").Logger(),
		db:  db,
	}
}

func (r *SyncHistoryRepo) Store(ctx context.Context, entry *domain.SyncHistoryEntry) error {
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}

	queryBuilder := r.db.squirrel.
		Insert("sync_history").
		Columns(
			"created_at",
			"direction",
			"api_key_name",
			"result",
			"status_code",
			"size_bytes",
			"duration_ms",
			"client_ip",
			"user_agent",
			"device_name",
			"error",
			"etag_result",
		).
		Values(
			entry.CreatedAt,
			entry.Direction,
			entry.APIKeyName,
			entry.Result,
			entry.StatusCode,
			entry.SizeBytes,
			entry.DurationMs,
			toNullString(entry.ClientIP),
			toNullString(entry.UserAgent),
			toNullString(entry.DeviceName),
			toNullString(entry.Error),
			toNullString(entry.ETagResult),
		).
		Suffix("RETURNING id").
		RunWith(r.db.handler)

	var retID int64
	err := queryBuilder.QueryRowContext(ctx).Scan(&retID)
	if err != nil {
		return errors.Wrap(err, "error executing store sync_history query")
	}

	entry.ID = retID
	return nil
}

func (r *SyncHistoryRepo) applyFilters(queryBuilder sq.SelectBuilder, params domain.SyncHistoryQueryParams) sq.SelectBuilder {
	if params.From != nil {
		queryBuilder = queryBuilder.Where(sq.GtOrEq{"created_at": *params.From})
	}
	if params.To != nil {
		queryBuilder = queryBuilder.Where(sq.LtOrEq{"created_at": *params.To})
	}
	if params.Direction != "" {
		queryBuilder = queryBuilder.Where(sq.Eq{"direction": params.Direction})
	}
	if params.APIKeyName != "" {
		queryBuilder = queryBuilder.Where(sq.Eq{"api_key_name": params.APIKeyName})
	}
	if params.Result != "" {
		queryBuilder = queryBuilder.Where(sq.Eq{"result": params.Result})
	}
	return queryBuilder
}

func (r *SyncHistoryRepo) List(ctx context.Context, params domain.SyncHistoryQueryParams) ([]domain.SyncHistoryEntry, int, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 50
	} else if limit > 200 {
		limit = 200
	}

	offset := params.Offset
	if offset < 0 {
		offset = 0
	}

	queryBuilder := r.db.squirrel.
		Select(
			"id",
			"created_at",
			"direction",
			"api_key_name",
			"result",
			"status_code",
			"size_bytes",
			"duration_ms",
			"client_ip",
			"user_agent",
			"device_name",
			"error",
			"etag_result",
			"COUNT(*) OVER() AS total_count",
		).
		From("sync_history")

	queryBuilder = r.applyFilters(queryBuilder, params)
	queryBuilder = queryBuilder.
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset))

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, 0, errors.Wrap(err, "error building list sync_history query")
	}

	rows, err := r.db.handler.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, errors.Wrap(err, "error executing list sync_history query")
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			r.log.Error().Err(closeErr).Msg("error closing rows")
		}
	}()

	entries := make([]domain.SyncHistoryEntry, 0)
	totalCount := 0

	for rows.Next() {
		var entry domain.SyncHistoryEntry
		var clientIP, userAgent, deviceName, errStr, etagResult sql.NullString

		err := rows.Scan(
			&entry.ID,
			&entry.CreatedAt,
			&entry.Direction,
			&entry.APIKeyName,
			&entry.Result,
			&entry.StatusCode,
			&entry.SizeBytes,
			&entry.DurationMs,
			&clientIP,
			&userAgent,
			&deviceName,
			&errStr,
			&etagResult,
			&totalCount,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "error scanning sync_history row")
		}

		entry.ClientIP = clientIP.String
		entry.UserAgent = userAgent.String
		entry.DeviceName = deviceName.String
		entry.Error = errStr.String
		entry.ETagResult = etagResult.String

		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, errors.Wrap(err, "error reading sync_history rows")
	}

	return entries, totalCount, nil
}

func (r *SyncHistoryRepo) Stats(ctx context.Context, params domain.SyncHistoryQueryParams) (*domain.SyncHistoryStats, error) {
	// 1. Overall stats
	overallBuilder := r.db.squirrel.
		Select(
			"COUNT(CASE WHEN direction = 'pull' THEN 1 END) as total_pulls",
			"COUNT(CASE WHEN direction = 'push' THEN 1 END) as total_pushes",
			"COUNT(CASE WHEN result = 'success' THEN 1 END) as success",
			"COUNT(CASE WHEN result = 'not_modified' THEN 1 END) as not_modified",
			"COUNT(CASE WHEN result = 'error' THEN 1 END) as failures",
			"COUNT(CASE WHEN result = 'conflict' THEN 1 END) as conflicts",
			"COALESCE(SUM(CASE WHEN direction = 'pull' THEN size_bytes ELSE 0 END), 0) as bytes_pulled",
			"COALESCE(SUM(CASE WHEN direction = 'push' THEN size_bytes ELSE 0 END), 0) as bytes_pushed",
			"MAX(created_at) as last_activity",
		).
		From("sync_history")

	overallBuilder = r.applyFilters(overallBuilder, params)

	query, args, err := overallBuilder.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "error building overall stats query")
	}

	var stats domain.SyncHistoryStats
	var lastActivitySQL sql.NullString

	row := r.db.handler.QueryRowContext(ctx, query, args...)
	err = row.Scan(
		&stats.TotalPulls,
		&stats.TotalPushes,
		&stats.Success,
		&stats.NotModified,
		&stats.Failures,
		&stats.Conflicts,
		&stats.BytesPulled,
		&stats.BytesPushed,
		&lastActivitySQL,
	)
	if err != nil {
		return nil, errors.Wrap(err, "error executing overall stats query")
	}

	if lastActivitySQL.Valid {
		lastActivity, err := time.Parse(time.RFC3339, lastActivitySQL.String)
		if err == nil {
			stats.LastActivity = &lastActivity
		} else {
			r.log.Debug().Err(err).Msg("failed to parse last_activity timestamp")
		}
	}

	// 2. Stats grouped by API Key name
	byKeyBuilder := r.db.squirrel.
		Select(
			"api_key_name",
			"COUNT(CASE WHEN direction = 'pull' THEN 1 END) as pulls",
			"COUNT(CASE WHEN direction = 'push' THEN 1 END) as pushes",
			"COUNT(CASE WHEN result = 'success' THEN 1 END) as success",
			"COUNT(CASE WHEN result = 'not_modified' THEN 1 END) as not_modified",
			"COUNT(CASE WHEN result = 'error' THEN 1 END) as failures",
			"COUNT(CASE WHEN result = 'conflict' THEN 1 END) as conflicts",
			"COALESCE(SUM(CASE WHEN direction = 'pull' THEN size_bytes ELSE 0 END), 0) as bytes_pulled",
			"COALESCE(SUM(CASE WHEN direction = 'push' THEN size_bytes ELSE 0 END), 0) as bytes_pushed",
			"MAX(created_at) as last_activity",
		).
		From("sync_history")

	byKeyBuilder = r.applyFilters(byKeyBuilder, params)
	byKeyBuilder = byKeyBuilder.
		GroupBy("api_key_name").
		OrderBy("api_key_name ASC")

	queryByKey, argsByKey, err := byKeyBuilder.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "error building by-key stats query")
	}

	rows, err := r.db.handler.QueryContext(ctx, queryByKey, argsByKey...)
	if err != nil {
		return nil, errors.Wrap(err, "error executing by-key stats query")
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			r.log.Error().Err(closeErr).Msg("error closing rows")
		}
	}()

	stats.ByKey = make([]domain.SyncHistoryKeyStats, 0)
	for rows.Next() {
		var keyStat domain.SyncHistoryKeyStats
		var keyLastActivitySQL sql.NullString
		err := rows.Scan(
			&keyStat.APIKeyName,
			&keyStat.Pulls,
			&keyStat.Pushes,
			&keyStat.Success,
			&keyStat.NotModified,
			&keyStat.Failures,
			&keyStat.Conflicts,
			&keyStat.BytesPulled,
			&keyStat.BytesPushed,
			&keyLastActivitySQL,
		)
		if err != nil {
			return nil, errors.Wrap(err, "error scanning by-key stats row")
		}
		if keyLastActivitySQL.Valid {
			keyLastActivity, err := time.Parse(time.RFC3339, keyLastActivitySQL.String)
			if err == nil {
				keyStat.LastActivity = &keyLastActivity
			} else {
				r.log.Debug().Err(err).Msg("failed to parse key last_activity timestamp")
			}
		}
		stats.ByKey = append(stats.ByKey, keyStat)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error reading by-key stats rows")
	}

	return &stats, nil
}

func (r *SyncHistoryRepo) DeleteOlderThan(ctx context.Context, before time.Time) (int64, error) {
	queryBuilder := r.db.squirrel.
		Delete("sync_history").
		Where(sq.Lt{"created_at": before})

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return 0, errors.Wrap(err, "error building delete sync_history query")
	}

	res, err := r.db.handler.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, errors.Wrap(err, "error executing delete sync_history query")
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, errors.Wrap(err, "error getting rows affected for delete sync_history")
	}

	return rowsAffected, nil
}
