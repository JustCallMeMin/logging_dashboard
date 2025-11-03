package httpapi

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
	ErrValidation = errors.New("validation")
)

type Service struct {
	repo PostRepo
	now  func() time.Time
}

func NewService(r PostRepo) *Service {
	return &Service{repo: r, now: time.Now}
}

type Post struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreatePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type UpdatePost struct {
	Title *string `json:"title,omitempty"`
	Body  *string `json:"body,omitempty"`
}

func (s *Service) ListPosts(ctx context.Context) ([]Post, error) {
	return s.repo.List(ctx)
}

func (s *Service) CreatePost(ctx context.Context, in CreatePost) (int64, error) {
	if len(in.Title) == 0 {
		return 0, ErrValidation
	}
	id, err := s.repo.Create(ctx, in)
	if err != nil {
		return 0, fmt.Errorf("%w", err)
	}
	return id, nil
}

func (s *Service) GetPost(ctx context.Context, id int64) (Post, error) {
	p, err := s.repo.Get(ctx, id)
	if err != nil {
		return Post{}, fmt.Errorf("%w", err)
	}
	return p, nil
}

func (s *Service) UpdatePost(ctx context.Context, id int64, in UpdatePost) error {
	if in.Title != nil && len(*in.Title) == 0 {
		return ErrValidation
	}
	if err := s.repo.Update(ctx, id, in); err != nil {
		return fmt.Errorf("%w", err)
	}
	return nil
}

func (s *Service) DeletePost(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("%w", err)
	}
	return nil
}
