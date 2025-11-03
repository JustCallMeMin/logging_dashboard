package repo

import (
	"context"
	"fmt"
	"sync"
	"time"
	"logging_dashboard/internal/models"
)

type MemoryRepo struct {
	mu     sync.RWMutex
	logs   []*models.LogEntry
	maxLogs int
}

func NewMemoryRepo(maxLogs int) *MemoryRepo {
	return &MemoryRepo{
		logs:    make([]*models.LogEntry, 0),
		maxLogs: maxLogs,
	}
}

func (r *MemoryRepo) Save(ctx context.Context, entry *models.LogEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.logs) >= r.maxLogs {
		r.logs = r.logs[1:]
	}

	r.logs = append(r.logs, entry)
	return nil
}

func (r *MemoryRepo) GetStats(ctx context.Context, timeframe string, serviceFilter, levelFilter string) (*models.LogStats, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	now := time.Now()
	var cutoff time.Time

	switch timeframe {
	case "1h":
		cutoff = now.Add(-1 * time.Hour)
	case "6h":
		cutoff = now.Add(-6 * time.Hour)
	case "24h":
		cutoff = now.Add(-24 * time.Hour)
	case "7d":
		cutoff = now.Add(-7 * 24 * time.Hour)
	default:
		cutoff = now.Add(-1 * time.Hour)
	}

	stats := &models.LogStats{
		ByLevel:   make(map[string]int),
		ByService: make(map[string]int),
		TimeRange: models.TimeRange{
			From: cutoff.Format(time.RFC3339),
			To:   now.Format(time.RFC3339),
		},
	}

	var errorCount int
	for _, log := range r.logs {
		if log.Timestamp.Before(cutoff) {
			continue
		}

		// Apply service filter
		if serviceFilter != "" && log.Service != serviceFilter {
			continue
		}

		// Apply level filter
		if levelFilter != "" && log.Level != levelFilter {
			continue
		}

		stats.TotalLogs++
		stats.ByLevel[log.Level]++
		stats.ByService[log.Service]++
		if log.Level == "error" {
			errorCount++
		}
	}

	if stats.TotalLogs > 0 {
		stats.ErrorRate = float64(errorCount) / float64(stats.TotalLogs)
	}

	return stats, nil
}

func (r *MemoryRepo) CleanupOldLogs(ctx context.Context, retentionDays int) (int, error) {
	if retentionDays <= 0 {
		return 0, fmt.Errorf("retentionDays must be greater than 0")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	cutoff := time.Now().Add(-time.Duration(retentionDays) * 24 * time.Hour)
	deletedCount := 0
	
	filteredLogs := make([]*models.LogEntry, 0)
	for _, log := range r.logs {
		if log.Timestamp.After(cutoff) {
			filteredLogs = append(filteredLogs, log)
		} else {
			deletedCount++
		}
	}
	
	r.logs = filteredLogs
	return deletedCount, nil
}

func (r *MemoryRepo) GetAllLogs(ctx context.Context) []*models.LogEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	logs := make([]*models.LogEntry, len(r.logs))
	copy(logs, r.logs)
	return logs
}

