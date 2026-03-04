package service

import (
	"context"

	audit "github.com/mahmud-off/log-audit/pkg/domain"
)

type AuditRepository interface {
	Insert(ctx context.Context, req *audit.LogItem) error
}

type AuditService struct {
	repo AuditRepository
}

func NewAuditService(repo AuditRepository) *AuditService {
	return &AuditService{
		repo: repo,
	}
}

func (s *AuditService) Insert(ctx context.Context, req *audit.LogRequest) error {
	itm := &audit.LogItem{
		Entity:    req.Entitiy.String(),
		Action:    req.Action.String(),
		EntityId:  req.EntitiyId,
		TimeStamp: req.Timestamp.AsTime(),
	}

	return s.repo.Insert(ctx, itm)
}
