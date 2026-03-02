package repository

import (
	"context"

	audit "github.com/mahmud-off/log-audit/pkg/domain"
)

type AuditRepository struct {
	//mongo
}

func NewAuditRepository() *AuditRepository {
	return &AuditRepository{}
}

func (r *AuditRepository) Insert(ctx context.Context, req *audit.LogRequest) error {
	//mongo
	return nil
}
