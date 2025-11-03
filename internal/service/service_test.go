package service

import (
	"context"
	"errors"
	"testing"
	"logging_dashboard/internal/models"
	"logging_dashboard/internal/repo"
)

func TestLogService_SubmitLog(t *testing.T) {
	tests := []struct {
		name      string
		req       *models.LogEntryRequest
		repoSetup func(*repo.FakeRepo)
		wantErr   bool
		errType   error
	}{
		{
			name: "success",
			req: &models.LogEntryRequest{
				Level:   "info",
				Service: "test-service",
				Message: "test message",
			},
			repoSetup: func(*repo.FakeRepo) {},
			wantErr:   false,
		},
		{
			name: "missing level",
			req: &models.LogEntryRequest{
				Service: "test-service",
				Message: "test message",
			},
			repoSetup: func(*repo.FakeRepo) {},
			wantErr:   true,
			errType:   models.ErrValidation,
		},
		{
			name: "missing service",
			req: &models.LogEntryRequest{
				Level:   "info",
				Message: "test message",
			},
			repoSetup: func(*repo.FakeRepo) {},
			wantErr:   true,
			errType:   models.ErrValidation,
		},
		{
			name: "missing message",
			req: &models.LogEntryRequest{
				Level:   "info",
				Service: "test-service",
			},
			repoSetup: func(*repo.FakeRepo) {},
			wantErr:   true,
			errType:   models.ErrValidation,
		},
		{
			name: "invalid level",
			req: &models.LogEntryRequest{
				Level:   "invalid",
				Service: "test-service",
				Message: "test message",
			},
			repoSetup: func(*repo.FakeRepo) {},
			wantErr:   true,
			errType:   models.ErrValidation,
		},
		{
			name: "repo save error",
			req: &models.LogEntryRequest{
				Level:   "info",
				Service: "test-service",
				Message: "test message",
			},
			repoSetup: func(f *repo.FakeRepo) {
				f.SetSaveError(errors.New("database error"))
			},
			wantErr: true,
		},
		{
			name: "with metadata",
			req: &models.LogEntryRequest{
				Level:    "warn",
				Service:  "test-service",
				Message:  "test message",
				Metadata: map[string]string{"key": "value"},
			},
			repoSetup: func(*repo.FakeRepo) {},
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeRepo := repo.NewFakeRepo()
			tt.repoSetup(fakeRepo)
			service := NewLogService(fakeRepo)

			resp, err := service.SubmitLog(context.Background(), tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SubmitLog() expected error, got nil")
					return
				}
				if tt.errType != nil && !errors.Is(err, tt.errType) {
					t.Errorf("SubmitLog() error = %v, want %v", err, tt.errType)
				}
				if resp != nil {
					t.Errorf("SubmitLog() expected nil response on error, got %v", resp)
				}
			} else {
				if err != nil {
					t.Errorf("SubmitLog() unexpected error = %v", err)
					return
				}
				if resp == nil {
					t.Errorf("SubmitLog() expected response, got nil")
					return
				}
				if resp.Level != tt.req.Level {
					t.Errorf("SubmitLog() level = %v, want %v", resp.Level, tt.req.Level)
				}
				if resp.Service != tt.req.Service {
					t.Errorf("SubmitLog() service = %v, want %v", resp.Service, tt.req.Service)
				}
				if resp.Message != tt.req.Message {
					t.Errorf("SubmitLog() message = %v, want %v", resp.Message, tt.req.Message)
				}
				if resp.ID == "" {
					t.Errorf("SubmitLog() ID should not be empty")
				}
				if resp.Timestamp == "" {
					t.Errorf("SubmitLog() timestamp should not be empty")
				}

				logs := fakeRepo.GetLogs()
				if len(logs) != 1 {
					t.Errorf("SubmitLog() expected 1 log saved, got %d", len(logs))
				}
			}
		})
	}
}

func TestLogService_GetStats(t *testing.T) {
	tests := []struct {
		name      string
		timeframe string
		repoSetup func(*repo.FakeRepo)
		wantErr   bool
		wantStats *models.LogStats
	}{
		{
			name:      "success",
			timeframe: "1h",
			repoSetup: func(f *repo.FakeRepo) {
				f.SetStats(&models.LogStats{
					TotalLogs: 100,
					ByLevel: map[string]int{
						"info":  80,
						"error": 20,
					},
					ByService: map[string]int{
						"service1": 60,
						"service2": 40,
					},
					ErrorRate: 0.2,
				})
			},
			wantErr: false,
			wantStats: &models.LogStats{
				TotalLogs: 100,
				ByLevel: map[string]int{
					"info":  80,
					"error": 20,
				},
				ByService: map[string]int{
					"service1": 60,
					"service2": 40,
				},
				ErrorRate: 0.2,
			},
		},
		{
			name:      "repo error",
			timeframe: "1h",
			repoSetup: func(f *repo.FakeRepo) {
				f.SetStatsError(errors.New("database error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeRepo := repo.NewFakeRepo()
			tt.repoSetup(fakeRepo)
			service := NewLogService(fakeRepo)

			stats, err := service.GetStats(context.Background(), tt.timeframe, "", "")

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetStats() expected error, got nil")
				}
				if stats != nil {
					t.Errorf("GetStats() expected nil stats on error, got %v", stats)
				}
			} else {
				if err != nil {
					t.Errorf("GetStats() unexpected error = %v", err)
					return
				}
				if stats == nil {
					t.Errorf("GetStats() expected stats, got nil")
					return
				}
				if stats.TotalLogs != tt.wantStats.TotalLogs {
					t.Errorf("GetStats() TotalLogs = %v, want %v", stats.TotalLogs, tt.wantStats.TotalLogs)
				}
				if stats.ErrorRate != tt.wantStats.ErrorRate {
					t.Errorf("GetStats() ErrorRate = %v, want %v", stats.ErrorRate, tt.wantStats.ErrorRate)
				}
			}
		})
	}
}

