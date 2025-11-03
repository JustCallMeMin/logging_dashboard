package repo

import (
	"context"
	"logging_dashboard/internal/models"
	"sync"
	"time"
)

type FakeRepo struct {
	mu         sync.RWMutex
	logs       []*models.LogEntry
	saveError  error
	statsError error
	stats      *models.LogStats
}

func NewFakeRepo() *FakeRepo {
	return &FakeRepo{
		logs: make([]*models.LogEntry, 0),
	}
}

func (f *FakeRepo) SetSaveError(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.saveError = err
}

func (f *FakeRepo) SetStatsError(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.statsError = err
}

func (f *FakeRepo) SetStats(stats *models.LogStats) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stats = stats
}

func (f *FakeRepo) Save(ctx context.Context, entry *models.LogEntry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.saveError != nil {
		return f.saveError
	}
	f.logs = append(f.logs, entry)
	return nil
}

func (f *FakeRepo) GetStats(ctx context.Context, timeframe string, serviceFilter, levelFilter string) (*models.LogStats, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	if f.statsError != nil {
		return nil, f.statsError
	}
	if f.stats != nil {
		return f.stats, nil
	}
	
	// Apply filters if needed
	filteredLogs := f.logs
	if serviceFilter != "" || levelFilter != "" {
		filtered := make([]*models.LogEntry, 0)
		for _, log := range f.logs {
			if serviceFilter != "" && log.Service != serviceFilter {
				continue
			}
			if levelFilter != "" && log.Level != levelFilter {
				continue
			}
			filtered = append(filtered, log)
		}
		filteredLogs = filtered
	}
	
	now := time.Now()
	return &models.LogStats{
		TotalLogs: len(filteredLogs),
		ByLevel:   make(map[string]int),
		ByService: make(map[string]int),
		ErrorRate: 0.0,
		TimeRange: models.TimeRange{
			From: now.Add(-1 * time.Hour).Format(time.RFC3339),
			To:   now.Format(time.RFC3339),
		},
	}, nil
}

func (f *FakeRepo) GetLogs() []*models.LogEntry {
	f.mu.RLock()
	defer f.mu.RUnlock()
	logs := make([]*models.LogEntry, len(f.logs))
	copy(logs, f.logs)
	return logs
}

func (f *FakeRepo) CleanupOldLogs(ctx context.Context, retentionDays int) (int, error) {
	// FakeRepo doesn't cleanup for testing purposes
	return 0, nil
}

var _ LogRepo = (*FakeRepo)(nil)

