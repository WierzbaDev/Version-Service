package server

import (
	"Version-Service/internal/db"
	"Version-Service/internal/version"
	"log"

	"github.com/gin-gonic/gin"
)

func Start() {
	database := db.Connect("/app/app_versions.db")

	repo := version.NewRepository(database)
	service := version.NewService(repo)
	handler := version.NewHandler(service)

	r := gin.Default()
	r.GET("/api/v1/version/check", handler.Check)
	r.POST("/api/v1/version", handler.Upsert)
	r.PUT("/api/v1/version", handler.Update)
	r.DELETE("/api/v1/version/:platform", handler.Delete)

	log.Println("Service started on :8090")
	r.Run(":8090")
}
