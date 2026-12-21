package main

import (
	"github.com/labstack/echo/v4"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"os"
	"project/internal/domain/model"
	"project/internal/infra/http/handler"
	"project/internal/infra/repository/usersql"
)

func main() {
	signingKey := []byte(os.Getenv("MESSENGER_JWT_SECRET"))
	if len(signingKey) < 32 {
		log.Fatal("Set MESSENGER_JWT_SECRET to at least 32 bytes")
	}
	dsn := os.Getenv("MESSENGER_DATABASE_DSN")
	if dsn == "" {
		panic("Set MESSENGER_DATABASE_DSN to a local PostgreSQL connection string")
	}
	db, err := gorm.Open(postgres.Open(dsn), new(gorm.Config))
	if err != nil {
		log.Fatalf("failed to connect database %v", err)
	}
	if err := db.AutoMigrate(new(model.User), new(model.Contact), new(model.Message), new(model.Chat)); err != nil {
		log.Fatalf("failed to run migrations %v", err)
	}

	app := echo.New()
	repoUser := usersql.New(db)
	handlerUser := handler.NewUser(repoUser, signingKey)
	handlerUser.Register(app.Group(""))

	if err := app.Start("127.0.0.1:8080"); err != nil {
		log.Fatalf("server failed to start %v", err)
	}
}
