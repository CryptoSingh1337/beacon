package postgres

import (
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type GrantProjection struct {
	SubjectType domain.SubjectType `db:"subject_type"`
	Role        string             `db:"role"`
	Permission  string             `db:"permission"`
	Effect      domain.Effect      `db:"effect"`
	Override    bool               `db:"is_override"`
}

type ProjectGrantProjection struct {
	ProjectId uint64 `db:"project_id"`
	GrantProjection
}

type PendingInvitationProjection struct {
	Id        uint64    `db:"id"`
	ProjectId uint64    `db:"project_id"`
	Project   string    `db:"project"`
	Email     string    `db:"email"`
	Role      string    `db:"role"`
	InvitedBy string    `db:"invited_by"`
	ExpiresAt time.Time `db:"expires_at"`
	CreatedAt time.Time `db:"created_at"`
}
