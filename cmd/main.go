package main

import (
	"fmt"
	"log"

	"github.com/mahmud-off/log-audit/internal/repository"
	"github.com/mahmud-off/log-audit/internal/server"
	"github.com/mahmud-off/log-audit/internal/service"
	"github.com/mahmud-off/log-audit/pkg/mondb"
)

func main() {

	mdb, err := mondb.NewMongoConnection(&mondb.MongoConnctionConfig{
		Addr: "localhost",
		Port: "27017",
		DB:   "audit",
	})
	if err != nil {
		log.Fatalf("Mongo connection error: %s", err.Error())
	}

	db := mdb.Database("audit")

	auditRepo := repository.NewAuditRepository(db)
	auditService := service.NewAuditService(auditRepo)
	auditSrv := server.NewAuditServer(auditService)
	srv := server.NewServer(auditSrv)

	fmt.Println("SERVER STARTED")

	if err := srv.LisetAndServe(9000); err != nil {
		log.Fatal(err)
	}
}
