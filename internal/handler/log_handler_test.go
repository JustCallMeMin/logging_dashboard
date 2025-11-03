package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"logging_dashboard/internal/models"
	"logging_dashboard/internal/repo"
	"logging_dashboard/internal/service"
)

func TestLogHandler_SubmitLog(t *testing.T) {
	tests := []struct {
		name           string
		body           interface{}
		serviceSetup   func(*service.LogService, *service.Streamer)
		wantStatus     int
		wantErrorCode  string
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "success",
			body: map[string]interface{}{
				"level":   "info",
				"service": "test-service",
				"message": "test message",
			},
			serviceSetup: func(*service.LogService, *service.Streamer) {},
			wantStatus:   http.StatusCreated,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp models.LogEntryResponse
				if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
					t.Errorf("SubmitLog() invalid JSON response: %v", err)
					return
				}
				if resp.Level != "info" {
					t.Errorf("SubmitLog() level = %v, want info", resp.Level)
				}
				if resp.Service != "test-service" {
					t.Errorf("SubmitLog() service = %v, want test-service", resp.Service)
				}
				if resp.Message != "test message" {
					t.Errorf("SubmitLog() message = %v, want test message", resp.Message)
				}
			},
		},
		{
			name: "invalid JSON",
			body: "invalid json",
			serviceSetup: func(*service.LogService, *service.Streamer) {},
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: "invalid_request",
		},
		{
			name: "validation error",
			body: map[string]interface{}{
				"level": "info",
			},
			serviceSetup: func(*service.LogService, *service.Streamer) {},
			wantStatus:   http.StatusUnprocessableEntity,
			wantErrorCode: "validation_error",
		},
		{
			name: "with metadata",
			body: map[string]interface{}{
				"level":    "warn",
				"service":  "test-service",
				"message":  "test message",
				"metadata": map[string]string{"key": "value"},
			},
			serviceSetup: func(*service.LogService, *service.Streamer) {},
			wantStatus:   http.StatusCreated,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp models.LogEntryResponse
				if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
					t.Errorf("SubmitLog() invalid JSON response: %v", err)
					return
				}
				if resp.Metadata == nil || resp.Metadata["key"] != "value" {
					t.Errorf("SubmitLog() metadata not preserved")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeRepo := repo.NewFakeRepo()
			logService := service.NewLogService(fakeRepo)
			streamer := service.NewStreamer(fakeRepo)
			tt.serviceSetup(logService, streamer)

			handler := NewLogHandler(logService, streamer)

			var bodyBytes []byte
			var err error
			if str, ok := tt.body.(string); ok {
				bodyBytes = []byte(str)
			} else {
				bodyBytes, err = json.Marshal(tt.body)
				if err != nil {
					t.Fatalf("Failed to marshal body: %v", err)
				}
			}

			req := httptest.NewRequest(http.MethodPost, "/api/v1/logs", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.SubmitLog(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("SubmitLog() status = %v, want %v", w.Code, tt.wantStatus)
			}

			if tt.wantErrorCode != "" {
				var errorResp models.ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
					t.Errorf("SubmitLog() invalid error JSON: %v", err)
					return
				}
				if errorResp.Error.Code != tt.wantErrorCode {
					t.Errorf("SubmitLog() error code = %v, want %v", errorResp.Error.Code, tt.wantErrorCode)
				}
			}

			if tt.validateResponse != nil {
				tt.validateResponse(t, w)
			}
		})
	}
}

func TestLogHandler_GetStats(t *testing.T) {
	tests := []struct {
		name           string
		query          string
		serviceSetup   func(*service.LogService, *service.Streamer)
		wantStatus     int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:  "success with default timeframe",
			query: "",
			serviceSetup: func(logService *service.LogService, streamer *service.Streamer) {
			},
			wantStatus: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var stats models.LogStats
				if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
					t.Errorf("GetStats() invalid JSON response: %v", err)
					return
				}
				if stats.TotalLogs < 0 {
					t.Errorf("GetStats() TotalLogs should be >= 0, got %v", stats.TotalLogs)
				}
				if stats.ErrorRate < 0 || stats.ErrorRate > 1 {
					t.Errorf("GetStats() ErrorRate should be between 0 and 1, got %v", stats.ErrorRate)
				}
			},
		},
		{
			name:  "success with custom timeframe",
			query: "?timeframe=24h",
			serviceSetup: func(logService *service.LogService, streamer *service.Streamer) {
			},
			wantStatus: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var stats models.LogStats
				if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
					t.Errorf("GetStats() invalid JSON response: %v", err)
					return
				}
				if stats.TotalLogs < 0 {
					t.Errorf("GetStats() TotalLogs should be >= 0, got %v", stats.TotalLogs)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeRepo := repo.NewFakeRepo()
			logService := service.NewLogService(fakeRepo)
			streamer := service.NewStreamer(fakeRepo)
			tt.serviceSetup(logService, streamer)

			handler := NewLogHandler(logService, streamer)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/logs/stats"+tt.query, nil)
			w := httptest.NewRecorder()

			handler.GetStats(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("GetStats() status = %v, want %v", w.Code, tt.wantStatus)
			}

			if tt.validateResponse != nil {
				tt.validateResponse(t, w)
			}
		})
	}
}

