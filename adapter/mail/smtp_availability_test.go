package mail

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mil-ast/odo24_mobile_backend/config"
)

// TestSMTPAvailability проверяет отправку письма по текущему config.yaml.
// Запуск: SMTP_CHECK=1 go test ./adapter/mail -run TestSMTPAvailability -v -count=1
func TestSMTPAvailability(t *testing.T) {
	if os.Getenv("SMTP_CHECK") != "1" {
		t.Skip("set SMTP_CHECK=1 to send a test email using config.yaml")
	}

	root := repoRoot(t)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(wd)
	})

	cfg, err := config.ReadConfig()
	if err != nil {
		t.Fatalf("read config.yaml: %v", err)
	}
	if cfg.SMTP.Host == "" || cfg.SMTP.Port == 0 || cfg.SMTP.From == "" || cfg.SMTP.Password == "" {
		t.Fatal("smtp host, port, from and password must be set in config.yaml")
	}

	sender, err := New(Options{
		Host:     cfg.SMTP.Host,
		Port:     cfg.SMTP.Port,
		From:     cfg.SMTP.From,
		Password: cfg.SMTP.Password,
	}, filepath.Join(root, "sendmail"))
	if err != nil {
		t.Fatalf("load mail templates: %v", err)
	}

	t.Logf("sending test email via %s:%d from %s to %s", cfg.SMTP.Host, cfg.SMTP.Port, cfg.SMTP.From, cfg.SMTP.From)
	if err = sender.SendRepairCode(cfg.SMTP.From, 123456); err != nil {
		t.Fatalf("smtp send failed: %v", err)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	for {
		if _, err = os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
