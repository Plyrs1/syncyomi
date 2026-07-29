package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/SyncYomi/SyncYomi/internal/domain"
	"github.com/SyncYomi/SyncYomi/internal/sync"
	"github.com/go-chi/chi/v5"
)

type syncService = sync.Service

type syncHandler struct {
	encoder     encoder
	syncService syncService
	cfg         *domain.Config
}

func newSyncHandler(encoder encoder, syncService syncService, cfg *domain.Config) *syncHandler {
	return &syncHandler{
		encoder:     encoder,
		syncService: syncService,
		cfg:         cfg,
	}
}

// syncEventRequest is the body for POST /api/sync/event (device-reported sync status).
type syncEventRequest struct {
	Event      string `json:"event"`
	DeviceName string `json:"device_name"`
	Message    string `json:"message"`
}

func (h syncHandler) Routes(r chi.Router) {
	r.Get("/content", h.getContent)
	r.Put("/content", h.putContent)
	r.Post("/event", h.reportEvent)
	r.Get("/history", h.getHistory)
	r.Get("/stats", h.getStats)
}

func (h syncHandler) getContent(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Token")
	etag := r.Header.Get("If-None-Match")

	startTime := time.Now()
	var statusCode int = http.StatusOK
	var sizeBytes int64 = 0
	var result string = domain.SyncHistoryResultSuccess
	var etagResult string = "none"
	if etag != "" {
		etagResult = "mismatch"
	}
	var errStr string = ""

	defer func() {
		durationMs := time.Since(startTime).Milliseconds()
		entry := &domain.SyncHistoryEntry{
			Direction:  domain.SyncDirectionPull,
			StatusCode: statusCode,
			SizeBytes:  sizeBytes,
			DurationMs: durationMs,
			Result:     result,
			ClientIP:   ReadUserIP(r),
			UserAgent:  r.Header.Get("User-Agent"),
			DeviceName: r.Header.Get("X-Device-Name"),
			Error:      errStr,
			ETagResult: etagResult,
		}
		if recordErr := h.syncService.RecordContentHistory(context.Background(), apiKey, entry); recordErr != nil {
			log.Println("failed to record content history:", recordErr)
		}
		if h.cfg != nil {
			go func() {
				if purgeErr := h.syncService.PurgeHistory(context.Background(), h.cfg.SyncHistoryRetentionDays); purgeErr != nil {
					log.Println("failed to purge sync history:", purgeErr)
				}
			}()
		}
	}()

	if etag != "" {
		etagInDb, err := h.syncService.GetSyncDataETag(r.Context(), apiKey)
		if err != nil {
			log.Println(err)
			statusCode = http.StatusInternalServerError
			result = domain.SyncHistoryResultError
			errStr = err.Error()
			h.encoder.StatusInternalError(w)
			return
		}

		if etagInDb != nil && etag == *etagInDb {
			// nothing changed after last request
			// see: https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/If-None-Match
			statusCode = http.StatusNotModified
			result = domain.SyncHistoryResultNotModified
			etagResult = "matched"
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}

	syncData, syncDataETag, err := h.syncService.GetSyncDataAndETag(r.Context(), apiKey)
	if err != nil {
		statusCode = http.StatusInternalServerError
		result = domain.SyncHistoryResultError
		errStr = err.Error()
		h.encoder.StatusInternalError(w)
		return
	}

	if syncData == nil {
		statusCode = http.StatusNotFound
		result = domain.SyncHistoryResultNotFound
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if syncDataETag != nil {
		w.Header().Set("ETag", *syncDataETag)
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(syncData)
	sizeBytes = int64(len(syncData))
}

func (h syncHandler) putContent(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Token")
	etag := r.Header.Get("If-Match")

	startTime := time.Now()
	var statusCode int = http.StatusOK
	var sizeBytes int64 = 0
	var result string = domain.SyncHistoryResultSuccess
	var etagResult string = "none"
	if etag != "" {
		etagResult = "mismatch"
	}
	var errStr string = ""

	defer func() {
		durationMs := time.Since(startTime).Milliseconds()
		entry := &domain.SyncHistoryEntry{
			Direction:  domain.SyncDirectionPush,
			StatusCode: statusCode,
			SizeBytes:  sizeBytes,
			DurationMs: durationMs,
			Result:     result,
			ClientIP:   ReadUserIP(r),
			UserAgent:  r.Header.Get("User-Agent"),
			DeviceName: r.Header.Get("X-Device-Name"),
			Error:      errStr,
			ETagResult: etagResult,
		}
		if recordErr := h.syncService.RecordContentHistory(context.Background(), apiKey, entry); recordErr != nil {
			log.Println("failed to record content history:", recordErr)
		}
		if h.cfg != nil {
			go func() {
				if purgeErr := h.syncService.PurgeHistory(context.Background(), h.cfg.SyncHistoryRetentionDays); purgeErr != nil {
					log.Println("failed to purge sync history:", purgeErr)
				}
			}()
		}
	}()

	// Read data from request body
	requestData, err := io.ReadAll(r.Body)
	if err != nil {
		statusCode = http.StatusBadRequest
		result = domain.SyncHistoryResultError
		errStr = err.Error()
		h.encoder.StatusResponse(r.Context(), w, map[string]string{"message": err.Error()}, http.StatusBadRequest)
		return
	}
	sizeBytes = int64(len(requestData))

	var newEtag *string
	if etag != "" {
		newEtag, err = h.syncService.SetSyncDataIfMatch(r.Context(), apiKey, etag, requestData)
	} else {
		newEtag, err = h.syncService.SetSyncData(r.Context(), apiKey, requestData)
	}
	if err != nil {
		statusCode = http.StatusInternalServerError
		result = domain.SyncHistoryResultError
		errStr = err.Error()
		h.encoder.StatusInternalError(w)
		return
	}

	if newEtag == nil {
		// syncdata was changed from other clients
		// see: https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/If-Match
		statusCode = http.StatusPreconditionFailed
		result = domain.SyncHistoryResultConflict
		etagResult = "mismatch"
		w.WriteHeader(http.StatusPreconditionFailed)
	} else {
		w.Header().Set("ETag", *newEtag)
		w.WriteHeader(http.StatusOK)
		etagResult = "updated"
	}
}

func (h syncHandler) reportEvent(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Token")
	if apiKey == "" {
		apiKey = r.URL.Query().Get("apikey")
	}
	if apiKey == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var body syncEventRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.encoder.StatusResponse(r.Context(), w, map[string]string{"message": "invalid JSON body"}, http.StatusBadRequest)
		return
	}
	if body.Event == "" {
		h.encoder.StatusResponse(r.Context(), w, map[string]string{"message": "event is required"}, http.StatusBadRequest)
		return
	}

	if err := h.syncService.ReportSyncEvent(r.Context(), apiKey, body.Event, body.DeviceName, body.Message); err != nil {
		if errors.Is(err, sync.ErrInvalidSyncEvent) {
			h.encoder.StatusResponse(r.Context(), w, map[string]string{"message": "invalid sync event"}, http.StatusBadRequest)
			return
		}
		log.Println(err)
		h.encoder.StatusInternalError(w)
		return
	}

	h.encoder.NoContent(w)
}

func (h syncHandler) getHistory(w http.ResponseWriter, r *http.Request) {
	var fromTime *time.Time
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			fromTime = &t
		} else {
			h.encoder.StatusResponse(r.Context(), w, errorResponse{Message: "invalid from time format, must be RFC3339"}, http.StatusBadRequest)
			return
		}
	} else {
		t := time.Now().AddDate(0, 0, -7)
		fromTime = &t
	}

	var toTime *time.Time
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			toTime = &t
		} else {
			h.encoder.StatusResponse(r.Context(), w, errorResponse{Message: "invalid to time format, must be RFC3339"}, http.StatusBadRequest)
			return
		}
	} else {
		t := time.Now()
		toTime = &t
	}

	direction := r.URL.Query().Get("direction")
	apiKeyName := r.URL.Query().Get("api_key_name")
	result := r.URL.Query().Get("result")
	limit := parseQueryInt(r, "limit", 50)
	offset := parseQueryInt(r, "offset", 0)

	params := domain.SyncHistoryQueryParams{
		From:       fromTime,
		To:         toTime,
		Direction:  direction,
		APIKeyName: apiKeyName,
		Result:     result,
		Limit:      limit,
		Offset:     offset,
	}

	entries, total, err := h.syncService.ListHistory(r.Context(), params)
	if err != nil {
		log.Println("failed to list sync history:", err)
		h.encoder.StatusInternalError(w)
		return
	}

	h.encoder.StatusResponse(r.Context(), w, map[string]interface{}{
		"items": entries,
		"total": total,
	}, http.StatusOK)
}

func (h syncHandler) getStats(w http.ResponseWriter, r *http.Request) {
	var fromTime *time.Time
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			fromTime = &t
		} else {
			h.encoder.StatusResponse(r.Context(), w, errorResponse{Message: "invalid from time format, must be RFC3339"}, http.StatusBadRequest)
			return
		}
	} else {
		t := time.Now().AddDate(0, 0, -7)
		fromTime = &t
	}

	var toTime *time.Time
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			toTime = &t
		} else {
			h.encoder.StatusResponse(r.Context(), w, errorResponse{Message: "invalid to time format, must be RFC3339"}, http.StatusBadRequest)
			return
		}
	} else {
		t := time.Now()
		toTime = &t
	}

	direction := r.URL.Query().Get("direction")
	apiKeyName := r.URL.Query().Get("api_key_name")

	params := domain.SyncHistoryQueryParams{
		From:       fromTime,
		To:         toTime,
		Direction:  direction,
		APIKeyName: apiKeyName,
	}

	stats, err := h.syncService.HistoryStats(r.Context(), params)
	if err != nil {
		log.Println("failed to get sync history stats:", err)
		h.encoder.StatusInternalError(w)
		return
	}

	h.encoder.StatusResponse(r.Context(), w, stats, http.StatusOK)
}

func parseQueryInt(r *http.Request, key string, defaultVal int) int {
	valStr := r.URL.Query().Get(key)
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultVal
	}
	return val
}
