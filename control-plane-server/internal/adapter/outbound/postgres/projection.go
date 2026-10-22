package postgres

import "github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"

type GrantProjection struct {
	SubjectType domain.SubjectType `db:"subject_type"`
	Permission  string             `db:"permission"`
	Effect      domain.Effect      `db:"effect"`
	Override    bool               `db:"is_override"`
}
