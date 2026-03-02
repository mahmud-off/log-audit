package main

import (
	"fmt"
	"log"

	"github.com/mahmud-off/log-audit/internal/repository"
	"github.com/mahmud-off/log-audit/internal/server"
	"github.com/mahmud-off/log-audit/internal/service"
)

func main() {

	//mongo

	auditRepo := repository.NewAuditRepository()
	auditService := service.NewAuditService(auditRepo)
	auditSrv := server.NewAuditServer(auditService)
	srv := server.NewServer(auditSrv)

	fmt.Println("SERVER STARTED")

	if err := srv.LisetAndServe(9000); err != nil {
		log.Fatal(err)
	}
}
