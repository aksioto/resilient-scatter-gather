package mock

import (
	"context"
	"errors"
	"math/rand"
	"time"

	"resilient-scatter-gather/internal/domain"
)

var _ interface {
	GetUser(ctx context.Context) (domain.User, error)
} = UserService{}

var _ interface {
	CheckAccess(ctx context.Context) (domain.Permissions, error)
} = PermissionsService{}

var _ interface {
	GetContext(ctx context.Context) (domain.VectorContext, error)
} = VectorMemory{}

type UserService struct{}

func (UserService) GetUser(ctx context.Context) (domain.User, error) {
	select {
	case <-time.After(10 * time.Millisecond):
		return domain.User{ID: "user-42", Name: "Ada Lovelace"}, nil
	case <-ctx.Done():
		return domain.User{}, ctx.Err()
	}
}

type PermissionsService struct{}

func (PermissionsService) CheckAccess(ctx context.Context) (domain.Permissions, error) {
	select {
	case <-time.After(50 * time.Millisecond):
		return domain.Permissions{CanView: true}, nil
	case <-ctx.Done():
		return domain.Permissions{}, ctx.Err()
	}
}

type VectorMemory struct{}

func (VectorMemory) GetContext(ctx context.Context) (domain.VectorContext, error) {
	delay := 100*time.Millisecond + time.Duration(rand.Int63n(int64(2900*time.Millisecond)))

	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return domain.VectorContext{}, ctx.Err()
	}

	if rand.Intn(100) < 20 {
		return domain.VectorContext{}, errors.New("vector memory overload")
	}

	return domain.VectorContext{
		Snippets: []string{
			"Customer mentioned latency issues.",
			"Prefers concise updates.",
		},
	}, nil
}
