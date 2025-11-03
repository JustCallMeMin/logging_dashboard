package httpapi

import (
	"context"
	"testing"
	"time"
)

type fakeRepo struct {
	store map[int64]Post
	seq   int64
}

func newFake() *fakeRepo { return &fakeRepo{store: map[int64]Post{}} }

func (f *fakeRepo) List(ctx context.Context) ([]Post, error) {
	out := make([]Post, 0, len(f.store))
	for _, v := range f.store {
		out = append(out, v)
	}
	return out, nil
}
func (f *fakeRepo) Get(ctx context.Context, id int64) (Post, error) {
	v, ok := f.store[id]
	if !ok { return Post{}, ErrNotFound }
	return v, nil
}
func (f *fakeRepo) Create(ctx context.Context, in CreatePost) (int64, error) {
	f.seq++
	id := f.seq
	now := time.Now()
	f.store[id] = Post{ID: id, Title: in.Title, Body: in.Body, CreatedAt: now, UpdatedAt: now}
	return id, nil
}
func (f *fakeRepo) Update(ctx context.Context, id int64, in UpdatePost) error {
	v, ok := f.store[id]
	if !ok { return ErrNotFound }
	if in.Title != nil { v.Title = *in.Title }
	if in.Body != nil { v.Body = *in.Body }
	v.UpdatedAt = time.Now()
	f.store[id] = v
	return nil
}
func (f *fakeRepo) Delete(ctx context.Context, id int64) error {
	if _, ok := f.store[id]; !ok { return ErrNotFound }
	delete(f.store, id)
	return nil
}

func TestService_CreateAndGet(t *testing.T) {
	svc := NewService(newFake())
	ctx := context.Background()

	id, err := svc.CreatePost(ctx, CreatePost{Title: "a", Body: "b"})
	if err != nil { t.Fatalf("unexpected err: %v", err) }

	got, err := svc.GetPost(ctx, id)
	if err != nil { t.Fatalf("unexpected err: %v", err) }
	if got.Title != "a" || got.Body != "b" {
		t.Fatalf("mismatch: %+v", got)
	}
}

func TestService_Validation(t *testing.T) {
	svc := NewService(newFake())
	_, err := svc.CreatePost(context.Background(), CreatePost{})
	if err != ErrValidation { t.Fatalf("want ErrValidation, got %v", err) }
}
