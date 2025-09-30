package usecase

import (
	"bytes"
	"github.com/wneessen/go-mail"
	"html/template"
	"log"
	"os"
	"template/internal/entity"
)

type MailUseCase struct {
	client *mail.Client
}

func NewMailUseCase(client *mail.Client) *MailUseCase {
	return &MailUseCase{
		client: client,
	}
}

func (m *MailUseCase) SendCreateUserMail(user *entity.User) error {
	cwd, err := os.Getwd()
	if err != nil {
		log.Println(err)
	}

	log.Println(cwd)
	log.Println(user.Email)

	tmpl, err := template.ParseFiles(cwd + "/templates/create_user_email_template.html")

	if err != nil {
		log.Printf("failed to parse mail web: %s", err)
	}

	log.Printf(tmpl.Name())

	body := new(bytes.Buffer)

	err = tmpl.ExecuteTemplate(body, "create_user_email_template.html", user)

	if err != nil {
		log.Printf("failed to execute mail web: %s", err)
	}

	msg := mail.NewMsg()
	if err := msg.From("dev@goldenclouddev.com.br"); err != nil {
		log.Printf("failed to set FROM address: %s", err)
	}
	if err := msg.To(user.Email); err != nil {
		log.Printf("failed to set TO address: %s", err)
	}
	msg.Subject("Bem vindo ao Bondinho!")
	msg.SetBodyString(mail.TypeTextHTML, body.String())

	if err := m.client.DialAndSend(msg); err != nil {
		log.Printf("failed to deliver mail: %s", err)
	}

	return nil
}

func (m *MailUseCase) SendResetPasswordUserMail(user *entity.User) error {
	cwd, err := os.Getwd()

	if err != nil {
		log.Println(err)
	}

	tmpl, err := template.ParseFiles(cwd + "/templates/user_reset_password.html")

	if err != nil {
		log.Printf("failed to parse mail web: %s", err)
	}

	body := new(bytes.Buffer)

	err = tmpl.ExecuteTemplate(body, "user_reset_password.html", user)

	if err != nil {
		log.Printf("failed to execute mail web: %s", err)
	}

	msg := mail.NewMsg()
	if err := msg.From("dev@goldenclouddev.com.br"); err != nil {
		log.Printf("failed to set FROM address: %s", err)
	}
	if err := msg.To(user.Email); err != nil {
		log.Printf("failed to set TO address: %s", err)
	}
	msg.Subject("Resetar Senha")
	msg.SetBodyString(mail.TypeTextHTML, body.String())

	if err := m.client.DialAndSend(msg); err != nil {
		log.Printf("failed to deliver mail: %s", err)
	}

	return nil
}
