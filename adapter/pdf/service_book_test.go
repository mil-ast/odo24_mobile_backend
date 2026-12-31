package pdf_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/mil-ast/odo24_mobile_backend/adapter/pdf"
	"github.com/mil-ast/odo24_mobile_backend/domain"
)

func TestBuildServiceBook(t *testing.T) {
	groups := []domain.Group{
		{GroupID: 1, Name: "Плановое обслуживание", Sort: 1},
		{GroupID: 2, Name: "Тормозная система", Sort: 2},
	}

	// Заполняем страницу истории, чтобы проверить отдельный лист для записей от руки.
	var services []domain.CarServiceRow
	for i := 1; i <= 23; i++ {
		odo := uint32(60_000 + i*5_000)
		price := uint32(7_500 + i*100)
		description := "Замена масла и фильтра"
		services = append(services, domain.CarServiceRow{
			GroupID:     1,
			Dt:          fmt.Sprintf("%d-%02d-12", 2018+(i-1)/4, 1+(i-1)%4*3),
			Odo:         &odo,
			Price:       &price,
			Description: &description,
		})
	}

	odo, price := uint32(171_200), uint32(18_500)
	description := "Заменили передние тормозные колодки.\r\nПроверили состояние дисков и уровень тормозной жидкости."
	services = append(services, domain.CarServiceRow{
		GroupID:     2,
		Dt:          "2023-06-20",
		Odo:         &odo,
		Price:       &price,
		Description: &description,
	})

	data, err := (pdf.Builder{}).Build("Toyota Land Cruiser Prado 2.8D", groups, services)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
		t.Fatal("у сформированного PDF отсутствует заголовок или маркер конца файла")
	}
	// Обложка, плановое обслуживание, лист для рукописных записей и тормозная система.
	if pages := bytes.Count(data, []byte("<</Type /Page\n")); pages != 4 {
		t.Fatalf("число страниц PDF = %d, ожидалось 4", pages)
	}

	outputPath, err := filepath.Abs(filepath.Join("..", "..", "output", "pdf", "service-book.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outputPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("PDF сохранён в %s", outputPath)
}
