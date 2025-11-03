package httpapi

import "context"

type PostRepo interface {
	List(ctx context.Context) ([]Post, error)
	Get(ctx context.Context, id int64) (Post, error)
	Create(ctx context.Context, in CreatePost) (int64, error)
	Update(ctx context.Context, id int64, in UpdatePost) error
	Delete(ctx context.Context, id int64) error
}
