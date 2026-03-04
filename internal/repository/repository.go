package repository

import (
	"context"

	audit "github.com/mahmud-off/log-audit/pkg/domain"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AuditRepository struct {
	mdb *mongo.Database
}

func NewAuditRepository(mdb *mongo.Database) *AuditRepository {
	return &AuditRepository{mdb: mdb}
}

func (r *AuditRepository) Insert(ctx context.Context, req *audit.LogItem) error {
	_, err := r.mdb.Collection("logs").InsertOne(ctx, req)

	return err
}
