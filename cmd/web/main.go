package main

import (
	_ "ariga.io/atlas-provider-gorm/gormschema"
	"context"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/wneessen/go-mail"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"os"
	"os/signal"
	"template/configs"
	"template/internal/infra/web/webserver"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	env, err := configs.LoadConfig()

	if err != nil {
		log.Fatalf("failed to load configurations: %s", err)
	}

	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s search_path=%s sslmode=disable",
		env.Database.Host,
		env.Database.Port,
		env.Database.User,
		env.Database.Password,
		env.Database.Name,
		env.Database.Schema,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatalf("failed to connect to database: %s", err)
	}

	validate := validator.New(validator.WithRequiredStructEnabled())

	mailClient, err := mail.NewClient(env.Email.Host,
		mail.WithPort(env.Email.Port),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithTLSPortPolicy(mail.TLSMandatory),
		mail.WithUsername(env.Email.User),
		mail.WithPassword(env.Email.Pass),
	)

	if err != nil {
		log.Fatalf("failed to create new mail delivery client: %s", err)
	}

	server := webserver.NewWebServer(env.HTTP.Port)
	server.SetDefaultConfigurations(db)

	server.Router.Route("/", func(r chi.Router) {
		NewUserHandler(r, validate, mailClient)
		NewAuthHandler(r)
	})

	log.Default().Println("Starting web server on port", env.HTTP.Port)
	server.Start()

	go func() {
		server.Start()
	}()

	select {
	case err = <-server.SrvErr:
		return
	case <-ctx.Done():
		// Wait for first CTRL+C.
		stop()
	}

	err = server.Shutdown(ctx)
}
