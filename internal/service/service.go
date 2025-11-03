package service

import (
	"context"
	"fmt"
	"time"
	"crypto/rand"
	"encoding/hex"
	"logging_dashboard/internal/models"
	"logging_dashboard/internal/repo"
)

type LogService struct {
	repo repo.LogRepo
}

func NewLogService(repo repo.LogRepo) *LogService {
	return &LogService{repo: repo}
}

func (s *LogService) SubmitLog(ctx context.Context, req *models.LogEntryRequest) (*models.LogEntryResponse, error) {
	if req.Level == "" || req.Service == "" || req.Message == "" {
		return nil, fmt.Errorf("%w: missing required fields", models.ErrValidation)
	}

	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[req.Level] {
		return nil, fmt.Errorf("%w: invalid level", models.ErrValidation)
	}

	id := generateID()
	now := time.Now()

	entry := &models.LogEntry{
		ID:        id,
		Timestamp: now,
		Level:     req.Level,
		Service:   req.Service,
		Message:   req.Message,
		Metadata:  req.Metadata,
	}

	if err := s.repo.Save(ctx, entry); err != nil {
		return nil, fmt.Errorf("failed to save log: %w", err)
	}

	return &models.LogEntryResponse{
		ID:        entry.ID,
		Timestamp: entry.Timestamp.Format(time.RFC3339),
		Level:     entry.Level,
		Service:   entry.Service,
		Message:   entry.Message,
		Metadata:  entry.Metadata,
	}, nil
}

func (s *LogService) GetStats(ctx context.Context, timeframe string, serviceFilter, levelFilter string) (*models.LogStats, error) {
	stats, err := s.repo.GetStats(ctx, timeframe, serviceFilter, levelFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}
	return stats, nil
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

