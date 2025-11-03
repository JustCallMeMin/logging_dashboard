package repo

import (
	"context"
	"testing"
	"time"
	"logging_dashboard/internal/models"
)

func TestMemoryRepo_Save(t *testing.T) {
	tests := []struct {
		name      string
		entry     *models.LogEntry
		wantCount int
	}{
		{
			name: "save single entry",
			entry: &models.LogEntry{
				ID:        "1",
				Timestamp: time.Now(),
				Level:     "info",
				Service:   "test",
				Message:   "test message",
			},
			wantCount: 1,
		},
		{
			name: "save multiple entries",
			entry: &models.LogEntry{
				ID:        "2",
				Timestamp: time.Now(),
				Level:     "error",
				Service:   "test",
				Message:   "error message",
			},
			wantCount: 2,
		},
	}

	repo := NewMemoryRepo(1000)
	ctx := context.Background()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := repo.Save(ctx, tt.entry); err != nil {
				t.Errorf("Save() error = %v", err)
				return
			}

			allLogs := repo.GetAllLogs(ctx)
			if len(allLogs) != tt.wantCount {
				t.Errorf("Save() log count = %v, want %v", len(allLogs), tt.wantCount)
			}

			if len(allLogs) > 0 {
				lastLog := allLogs[len(allLogs)-1]
				if lastLog.ID != tt.entry.ID {
					t.Errorf("Save() ID = %v, want %v", lastLog.ID, tt.entry.ID)
				}
				if lastLog.Level != tt.entry.Level {
					t.Errorf("Save() Level = %v, want %v", lastLog.Level, tt.entry.Level)
				}
			}
		})
	}
}

func TestMemoryRepo_MaxLogs(t *testing.T) {
	repo := NewMemoryRepo(3)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		entry := &models.LogEntry{
			ID:        string(rune('0' + i)),
			Timestamp: time.Now(),
			Level:     "info",
			Service:   "test",
			Message:   "message",
		}
		if err := repo.Save(ctx, entry); err != nil {
			t.Errorf("Save() error = %v", err)
		}
	}

	allLogs := repo.GetAllLogs(ctx)
	if len(allLogs) != 3 {
		t.Errorf("MaxLogs() count = %v, want 3", len(allLogs))
	}

	if allLogs[0].ID != "2" {
		t.Errorf("MaxLogs() first log ID = %v, want '2' (oldest should be removed)", allLogs[0].ID)
	}
}

func TestMemoryRepo_GetStats(t *testing.T) {
	tests := []struct {
		name      string
		timeframe string
		setupLogs func(*MemoryRepo)
		wantTotal int
		wantError int
	}{
		{
			name:      "1h timeframe",
			timeframe: "1h",
			setupLogs: func(r *MemoryRepo) {
				ctx := context.Background()
				now := time.Now()
				r.Save(ctx, &models.LogEntry{
					ID:        "1",
					Timestamp: now.Add(-30 * time.Minute),
					Level:     "info",
					Service:   "service1",
					Message:   "message",
				})
				r.Save(ctx, &models.LogEntry{
					ID:        "2",
					Timestamp: now.Add(-2 * time.Hour),
					Level:     "error",
					Service:   "service1",
					Message:   "error",
				})
			},
			wantTotal: 1,
			wantError: 0,
		},
		{
			name:      "24h timeframe",
			timeframe: "24h",
			setupLogs: func(r *MemoryRepo) {
				ctx := context.Background()
				now := time.Now()
				r.Save(ctx, &models.LogEntry{
					ID:        "1",
					Timestamp: now.Add(-12 * time.Hour),
					Level:     "info",
					Service:   "service1",
					Message:   "message",
				})
				r.Save(ctx, &models.LogEntry{
					ID:        "2",
					Timestamp: now.Add(-12 * time.Hour),
					Level:     "error",
					Service:   "service2",
					Message:   "error",
				})
			},
			wantTotal: 2,
			wantError: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewMemoryRepo(1000)
			tt.setupLogs(repo)

			ctx := context.Background()
			stats, err := repo.GetStats(ctx, tt.timeframe, "", "")
			if err != nil {
				t.Errorf("GetStats() error = %v", err)
				return
			}

			if stats.TotalLogs != tt.wantTotal {
				t.Errorf("GetStats() TotalLogs = %v, want %v", stats.TotalLogs, tt.wantTotal)
			}

			if stats.ByLevel["error"] != tt.wantError {
				t.Errorf("GetStats() ByLevel[error] = %v, want %v", stats.ByLevel["error"], tt.wantError)
			}

			if stats.ErrorRate < 0 || stats.ErrorRate > 1 {
				t.Errorf("GetStats() ErrorRate = %v, should be between 0 and 1", stats.ErrorRate)
			}
		})
	}
}

