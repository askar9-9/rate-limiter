package repo

import (
	"context"
	"fmt"
)

type Repo struct {
	stg Storage
}

func NewRepo(s Storage) *Repo {
	return &Repo{
		stg: s,
	}
}

func (r *Repo) Get(ctx context.Context, key string) ([]byte, error) {
	data, err := r.stg.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("r.stg.Get: %w", err)
	}

	return data, nil
}
func (r *Repo) Set(ctx context.Context, key string, value []byte) error {
	if err := r.stg.Set(ctx, key, value); err != nil {
		return fmt.Errorf("r.stg.Set: %w", err)
	}

	return nil
}
func (r *Repo) Delete(ctx context.Context, key string) error {
	if err := r.stg.Delete(ctx, key); err != nil {
		return fmt.Errorf("r.stg.Delete: %w", err)
	}

	return nil
}
