package gateway

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"resilient-scatter-gather/internal/domain"
)

type stubUser struct {
	user  domain.User
	err   error
	delay time.Duration
}

func (s *stubUser) GetUser(ctx context.Context) (domain.User, error) {
	select {
	case <-time.After(s.delay):
		return s.user, s.err
	case <-ctx.Done():
		return domain.User{}, ctx.Err()
	}
}

type stubPerms struct {
	perms domain.Permissions
	err   error
	delay time.Duration
}

func (s *stubPerms) CheckAccess(ctx context.Context) (domain.Permissions, error) {
	select {
	case <-time.After(s.delay):
		return s.perms, s.err
	case <-ctx.Done():
		return domain.Permissions{}, ctx.Err()
	}
}

type stubVector struct {
	ctx   domain.VectorContext
	err   error
	delay time.Duration
}

func (s *stubVector) GetContext(ctx context.Context) (domain.VectorContext, error) {
	select {
	case <-time.After(s.delay):
		return s.ctx, s.err
	case <-ctx.Done():
		return domain.VectorContext{}, ctx.Err()
	}
}

func TestAggregator_GetChatSummary(t *testing.T) {
	tests := []struct {
		name         string
		user         *stubUser
		perms        *stubPerms
		vector       *stubVector
		sla          time.Duration
		wantErr      bool
		errContains  string
		wantDegraded bool
		checkVector  bool
	}{
		{
			name:         "all services OK",
			user:         &stubUser{user: domain.User{ID: "1", Name: "Alice"}, delay: 10 * time.Millisecond},
			perms:        &stubPerms{perms: domain.Permissions{CanView: true}, delay: 50 * time.Millisecond},
			vector:       &stubVector{ctx: domain.VectorContext{Snippets: []string{"a", "b"}}, delay: 80 * time.Millisecond},
			sla:          200 * time.Millisecond,
			wantErr:      false,
			wantDegraded: false,
			checkVector:  true,
		},
		{
			name:         "vector slow - degraded",
			user:         &stubUser{user: domain.User{ID: "1"}, delay: 10 * time.Millisecond},
			perms:        &stubPerms{perms: domain.Permissions{CanView: true}, delay: 50 * time.Millisecond},
			vector:       &stubVector{ctx: domain.VectorContext{Snippets: []string{"x"}}, delay: 500 * time.Millisecond},
			sla:          200 * time.Millisecond,
			wantErr:      false,
			wantDegraded: true,
			checkVector:  false,
		},
		{
			name:         "vector fails - degraded",
			user:         &stubUser{user: domain.User{ID: "1"}, delay: 10 * time.Millisecond},
			perms:        &stubPerms{perms: domain.Permissions{CanView: true}, delay: 50 * time.Millisecond},
			vector:       &stubVector{err: errors.New("overload"), delay: 80 * time.Millisecond},
			sla:          200 * time.Millisecond,
			wantErr:      false,
			wantDegraded: true,
			checkVector:  false,
		},
		{
			name:        "user fails - error",
			user:        &stubUser{err: errors.New("db down"), delay: 5 * time.Millisecond},
			perms:       &stubPerms{perms: domain.Permissions{CanView: true}, delay: 50 * time.Millisecond},
			vector:      &stubVector{ctx: domain.VectorContext{}, delay: 80 * time.Millisecond},
			sla:         200 * time.Millisecond,
			wantErr:     true,
			errContains: "user service",
		},
		{
			name:        "permissions fails - error",
			user:        &stubUser{user: domain.User{ID: "1"}, delay: 10 * time.Millisecond},
			perms:       &stubPerms{err: errors.New("auth down"), delay: 30 * time.Millisecond},
			vector:      &stubVector{ctx: domain.VectorContext{}, delay: 80 * time.Millisecond},
			sla:         200 * time.Millisecond,
			wantErr:     true,
			errContains: "permissions service",
		},
		{
			name:        "critical service timeout - error",
			user:        &stubUser{user: domain.User{ID: "1"}, delay: 300 * time.Millisecond},
			perms:       &stubPerms{perms: domain.Permissions{CanView: true}, delay: 50 * time.Millisecond},
			vector:      &stubVector{ctx: domain.VectorContext{}, delay: 80 * time.Millisecond},
			sla:         200 * time.Millisecond,
			wantErr:     true,
			errContains: "timeout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agg := NewAggregator(tt.user, tt.perms, tt.vector, tt.sla)

			summary, err := agg.GetChatSummary(context.Background())

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantDegraded, summary.Degraded)

			if tt.checkVector {
				assert.NotNil(t, summary.Context)
			} else {
				assert.Nil(t, summary.Context)
			}
		})
	}
}

func TestAggregator_SLAEnforced(t *testing.T) {
	agg := NewAggregator(
		&stubUser{user: domain.User{ID: "1"}, delay: 10 * time.Millisecond},
		&stubPerms{perms: domain.Permissions{CanView: true}, delay: 50 * time.Millisecond},
		&stubVector{ctx: domain.VectorContext{}, delay: 3 * time.Second},
		200*time.Millisecond,
	)

	start := time.Now()
	_, err := agg.GetChatSummary(context.Background())
	elapsed := time.Since(start)

	require.NoError(t, err)
	assert.Less(t, elapsed, 250*time.Millisecond, "SLA violated: took %v", elapsed)
}
