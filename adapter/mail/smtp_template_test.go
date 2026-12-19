package mail

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFillAddressesSupportsBothTemplateFormats(t *testing.T) {
	from := "noreply@example.com"
	to := "user@example.com"

	legacy := fillAddresses("From: %s\nTo: %s\n", from, to)
	if legacy != "From: noreply@example.com\nTo: user@example.com\n" {
		t.Fatalf("legacy template: %q", legacy)
	}

	named := fillAddresses("From: __FROM_ADDR__\nTo: __TO_ADDR__\n", from, to)
	if named != "From: noreply@example.com\nTo: user@example.com\n" {
		t.Fatalf("named template: %q", named)
	}
}

func TestCurrentTemplatesAcceptAddressPlaceholders(t *testing.T) {
	root := repoRoot(t)
	for _, name := range []string{"confirm_email.eml", "confirm_repair_code.eml"} {
		body, err := os.ReadFile(filepath.Join(root, "sendmail", name))
		if err != nil {
			t.Fatal(err)
		}
		letter := fillAddresses(string(body), "noreply@example.com", "user@example.com")
		if strings.Contains(letter, "%s") || strings.Contains(letter, "__FROM_ADDR__") || strings.Contains(letter, "__TO_ADDR__") {
			t.Fatalf("%s still contains address placeholders", name)
		}
		if !strings.Contains(letter, "From: noreply@example.com") || !strings.Contains(letter, "To: user@example.com") {
			t.Fatalf("%s did not get from/to addresses", name)
		}
	}
}
