package mail

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"strings"

	email "github.com/mil-ast/sendmail"
)

const (
	typeConfirmEmail = iota
	typeRepairConfirmCode
)

type Options struct {
	Host     string
	Port     uint16
	From     string
	Password string
}

type Sender struct {
	options   Options
	templates map[int]string
}

func New(options Options, templateDir string) (*Sender, error) {
	files := map[int]string{
		typeConfirmEmail:      "confirm_email",
		typeRepairConfirmCode: "confirm_repair_code",
	}

	templates := make(map[int]string, len(files))
	for index, fileName := range files {
		body, err := os.ReadFile(fmt.Sprintf("%s/%s.eml", templateDir, fileName))
		if err != nil {
			return nil, err
		}
		templates[index] = string(body)
	}

	return &Sender{options: options, templates: templates}, nil
}

func (s *Sender) SendConfirmEmail(to string, code uint32) error {
	return s.send(to, typeConfirmEmail, code)
}

func (s *Sender) SendRepairCode(to string, code uint32) error {
	return s.send(to, typeRepairConfirmCode, code)
}

func (s *Sender) send(to string, tplID int, code uint32) error {
	templateBody, ok := s.templates[tplID]
	if !ok {
		return fmt.Errorf("template %d not found", tplID)
	}

	client, err := email.NewClient(email.Options{
		Host:     s.options.Host,
		Port:     s.options.Port,
		Login:    s.options.From,
		Password: s.options.Password,
	})
	if err != nil {
		return err
	}

	templateBody = fillAddresses(templateBody, s.options.From, to)

	buffer := new(bytes.Buffer)
	t := template.Must(template.New("letter").Parse(templateBody))
	if err = t.Execute(buffer, map[string]interface{}{"code": code}); err != nil {
		return err
	}

	letter := buffer.String()

	if err = client.Send(s.options.From, to, letter); err != nil {
		return err
	}
	return client.Quit()
}

func fillAddresses(templateBody, from, to string) string {
	if strings.Contains(templateBody, "%s") {
		return fmt.Sprintf(templateBody, from, to)
	}
	templateBody = strings.Replace(templateBody, "__FROM_ADDR__", from, 1)
	return strings.Replace(templateBody, "__TO_ADDR__", to, 1)
}
