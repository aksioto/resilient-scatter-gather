package gateway

import (
	"context"
	"fmt"
	"time"

	"resilient-scatter-gather/internal/domain"
)

type UserService interface {
	GetUser(ctx context.Context) (domain.User, error)
}

type PermissionsService interface {
	CheckAccess(ctx context.Context) (domain.Permissions, error)
}

type VectorMemory interface {
	GetContext(ctx context.Context) (domain.VectorContext, error)
}

type Aggregator struct {
	user   UserService
	perms  PermissionsService
	vector VectorMemory
	sla    time.Duration
}

func NewAggregator(user UserService, perms PermissionsService, vector VectorMemory, sla time.Duration) *Aggregator {
	return &Aggregator{
		user:   user,
		perms:  perms,
		vector: vector,
		sla:    sla,
	}
}

func (a *Aggregator) GetChatSummary(ctx context.Context) (domain.Summary, error) {
	ctx, cancel := context.WithTimeout(ctx, a.sla)
	defer cancel()

	type userResult struct {
		user domain.User
		err  error
	}
	type permsResult struct {
		perms domain.Permissions
		err   error
	}
	type vectorResult struct {
		ctx domain.VectorContext
		err error
	}

	userCh := make(chan userResult, 1)
	permsCh := make(chan permsResult, 1)
	vectorCh := make(chan vectorResult, 1)

	go func() {
		u, err := a.user.GetUser(ctx)
		userCh <- userResult{u, err}
	}()

	go func() {
		p, err := a.perms.CheckAccess(ctx)
		permsCh <- permsResult{p, err}
	}()

	go func() {
		v, err := a.vector.GetContext(ctx)
		vectorCh <- vectorResult{v, err}
	}()

	var (
		user  *domain.User
		perms *domain.Permissions
	)

	for user == nil || perms == nil {
		select {
		case r := <-userCh:
			if r.err != nil {
				return domain.Summary{}, fmt.Errorf("user service: %w", r.err)
			}
			user = &r.user
		case r := <-permsCh:
			if r.err != nil {
				return domain.Summary{}, fmt.Errorf("permissions service: %w", r.err)
			}
			perms = &r.perms
		case <-ctx.Done():
			return domain.Summary{}, fmt.Errorf("critical service timeout: %w", ctx.Err())
		}
	}

	summary := domain.Summary{
		User:        *user,
		Permissions: *perms,
	}

	select {
	case r := <-vectorCh:
		if r.err == nil {
			summary.Context = &r.ctx
		} else {
			summary.Degraded = true
		}
	case <-ctx.Done():
		summary.Degraded = true
	}

	return summary, nil
}
