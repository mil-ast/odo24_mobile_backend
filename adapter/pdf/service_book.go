package pdf

import (
	"bytes"
	_ "embed"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/mil-ast/odo24_mobile_backend/domain"
)

//go:embed fonts/DejaVuSans.ttf
var fontRegular []byte

//go:embed fonts/DejaVuSans-Bold.ttf
var fontBold []byte

const (
	fontFamily = "DejaVu"
	siteURL    = "https://odo24.ru"
	bookTitle  = "Сервисная книжка"

	marginX     = 15.0
	marginY     = 15.0
	tableWidth  = 180.0
	tableBottom = 273.0

	headerHeight    = 9.0
	rowPadding      = 2.5
	lineHeight      = 4.5
	manualRowHeight = 13.0
	minManualRows   = 4
)

var columns = [...]struct {
	title string
	width float64
	align string
}{
	{"Дата", 28, "C"},
	{"Пробег, км", 31, "C"},
	{"Цена, руб.", 32, "C"},
	{"Работы и примечания", 89, "L"},
}

// BuildServiceBook собирает сервисную книжку A4 с историей по группам
// и местом для записей от руки в конце каждого раздела.
func BuildServiceBook(carName string, groups []domain.Group, services []domain.CarServiceRow) ([]byte, error) {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetMargins(marginX, marginY, marginX)
	doc.SetAutoPageBreak(false, 0)
	doc.SetCellMargin(3)
	doc.SetLineWidth(0.2)
	doc.SetTitle(bookTitle, true)
	doc.AddUTF8FontFromBytes(fontFamily, "", fontRegular)
	doc.AddUTF8FontFromBytes(fontFamily, "B", fontBold)
	doc.SetFooterFunc(func() { drawFooter(doc) })

	drawTitlePage(doc, carName)

	servicesByGroup := make(map[uint64][]domain.CarServiceRow)
	for _, service := range services {
		servicesByGroup[service.GroupID] = append(servicesByGroup[service.GroupID], service)
	}

	for _, group := range sortedGroups(groups) {
		drawGroup(doc, group.Name, servicesByGroup[group.GroupID])
	}
	if len(groups) == 0 {
		drawGroup(doc, "История обслуживания", nil)
	}

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sortedGroups(groups []domain.Group) []domain.Group {
	result := make([]domain.Group, len(groups))
	copy(result, groups)

	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Sort == result[j].Sort {
			return result[i].GroupID < result[j].GroupID
		}
		return result[i].Sort < result[j].Sort
	})

	return result
}

func drawTitlePage(doc *fpdf.Fpdf, carName string) {
	doc.AddPage()
	drawBrand(doc, marginY)

	doc.SetFillColor(16, 105, 103)
	doc.Rect(marginX, 65, 16, 1.4, "F")

	doc.SetTextColor(24, 43, 53)
	doc.SetFont(fontFamily, "B", 39)
	doc.SetXY(marginX-doc.GetCellMargin(), 75)
	doc.CellFormat(tableWidth, 17, "Сервисная", "", 0, "L", false, 0, "")
	doc.SetXY(marginX-doc.GetCellMargin(), 92)
	doc.CellFormat(tableWidth, 17, "книжка", "", 0, "L", false, 0, "")

	doc.SetFont(fontFamily, "", 12)
	doc.SetTextColor(78, 96, 103)
	doc.SetXY(marginX-doc.GetCellMargin(), 114)
	doc.CellFormat(tableWidth, 8, "История технического обслуживания", "", 0, "L", false, 0, "")

	const cardY, inset, nameLineHeight = 145.0, 7.0, 8.0
	doc.SetFont(fontFamily, "B", 17)
	name := headingLines(doc, strings.TrimSpace(carName), tableWidth-2*inset, 10)
	doc.SetFillColor(241, 247, 247)
	doc.Rect(marginX, cardY, tableWidth, 27+float64(len(name))*nameLineHeight, "F")

	doc.SetTextColor(16, 105, 103)
	doc.SetFont(fontFamily, "B", 9)
	doc.SetXY(marginX+inset, cardY+5)
	doc.CellFormat(tableWidth-2*inset, 7, "АВТОМОБИЛЬ", "", 0, "L", false, 0, "")
	doc.SetTextColor(24, 43, 53)
	doc.SetFont(fontFamily, "B", 17)
	for i, line := range name {
		doc.SetXY(marginX+inset, cardY+15+float64(i)*nameLineHeight)
		doc.CellFormat(tableWidth-2*inset, nameLineHeight, line, "", 0, "L", false, 0, "")
	}
	if len(name) == 0 {
		doc.SetDrawColor(152, 165, 169)
		doc.Line(marginX+inset+doc.GetCellMargin(), cardY+21, marginX+tableWidth-inset, cardY+21)
	}
}

func drawBrand(doc *fpdf.Fpdf, y float64) {
	doc.SetTextColor(16, 105, 103)
	doc.SetFont(fontFamily, "B", 12)
	doc.SetXY(marginX-doc.GetCellMargin(), y)
	doc.CellFormat(tableWidth, 8, "ODO24", "", 0, "L", false, 0, "")
	doc.SetDrawColor(174, 191, 193)
	doc.Line(marginX, y+10, marginX+tableWidth, y+10)
}

func drawFooter(doc *fpdf.Fpdf) {
	doc.SetDrawColor(174, 191, 193)
	doc.Line(marginX, 280, marginX+tableWidth, 280)
	doc.SetTextColor(78, 96, 103)
	doc.SetFont(fontFamily, "", 8)
	doc.SetXY(marginX-doc.GetCellMargin(), 282)
	doc.CellFormat(tableWidth, 6, "odo24.ru", "", 0, "L", false, 0, siteURL)
	doc.SetXY(marginX+doc.GetCellMargin(), 282)
	doc.CellFormat(tableWidth, 6, strconv.Itoa(doc.PageNo()), "", 0, "R", false, 0, "")
}

func headingLines(doc *fpdf.Fpdf, title string, width float64, limit int) []string {
	lines := doc.SplitText(title, width)
	if len(lines) > limit {
		lines = lines[:limit]
		last := []rune(lines[limit-1])
		for len(last) > 0 && doc.GetStringWidth(string(last)+"…") > width-2*doc.GetCellMargin() {
			last = last[:len(last)-1]
		}
		lines[limit-1] = strings.TrimSpace(string(last)) + "…"
	}
	return lines
}

func startGroupPage(doc *fpdf.Fpdf, heading []string) {
	doc.AddPage()
	drawBrand(doc, marginY)
	doc.SetTextColor(78, 96, 103)
	doc.SetFont(fontFamily, "", 9)
	doc.SetXY(marginX+doc.GetCellMargin(), marginY)
	doc.CellFormat(tableWidth, 8, bookTitle, "", 0, "R", false, 0, "")

	doc.SetTextColor(24, 43, 53)
	doc.SetFont(fontFamily, "B", 20)
	doc.SetY(31)
	for _, line := range heading {
		doc.SetX(marginX - doc.GetCellMargin())
		doc.CellFormat(tableWidth+2*doc.GetCellMargin(), 9, line, "", 1, "L", false, 0, "")
	}
	doc.SetY(doc.GetY() + 4)
}

func drawTableHeader(doc *fpdf.Fpdf) {
	doc.SetTextColor(24, 43, 53)
	doc.SetFont(fontFamily, "B", 9)
	doc.SetFillColor(227, 238, 239)
	doc.SetDrawColor(152, 165, 169)
	doc.SetX(marginX)
	for _, column := range columns {
		doc.CellFormat(column.width, headerHeight, column.title, "1", 0, column.align, true, 0, "")
	}
	doc.SetY(doc.GetY() + headerHeight)
	doc.SetFont(fontFamily, "", 9)
}

func drawGroup(doc *fpdf.Fpdf, name string, services []domain.CarServiceRow) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "История обслуживания"
	}
	doc.SetFont(fontFamily, "B", 20)
	heading := headingLines(doc, name, tableWidth+2*doc.GetCellMargin(), 4)
	startGroupPage(doc, heading)
	drawTableHeader(doc)

	tableTop := doc.GetY()
	for _, service := range services {
		drawServiceRow(doc, heading, tableTop, service)
	}
	drawManualRows(doc, heading)
}

func drawServiceRow(doc *fpdf.Fpdf, heading []string, tableTop float64, service domain.CarServiceRow) {
	values := [len(columns)]string{formatDate(service.Dt), formatNumber(service.Odo), formatNumber(service.Price)}
	if service.Description != nil {
		values[3] = strings.TrimSpace(*service.Description)
	}

	var cells [len(columns)][]string
	lines := 1
	for i, value := range values {
		cells[i] = doc.SplitText(strings.ReplaceAll(value, "\r", ""), columns[i].width)
		lines = max(lines, len(cells[i]))
	}

	// Обычная запись переносится целиком, длинная делится по строкам текста.
	height := 2*rowPadding + float64(lines)*lineHeight
	if height <= tableBottom-tableTop && doc.GetY()+height > tableBottom {
		startGroupPage(doc, heading)
		drawTableHeader(doc)
	}
	for offset := 0; offset < lines; {
		available := int((tableBottom - doc.GetY() - 2*rowPadding) / lineHeight)
		if available < 1 {
			startGroupPage(doc, heading)
			drawTableHeader(doc)
			continue
		}
		count := min(lines-offset, available)
		height := 2*rowPadding + float64(count)*lineHeight
		x, y := marginX, doc.GetY()
		for i, column := range columns {
			doc.Rect(x, y, column.width, height, "D")
			for j := offset; j < min(offset+count, len(cells[i])); j++ {
				doc.SetXY(x, y+rowPadding+float64(j-offset)*lineHeight)
				doc.CellFormat(column.width, lineHeight, cells[i][j], "", 0, column.align, false, 0, "")
			}
			x += column.width
		}
		doc.SetY(y + height)
		offset += count
	}
}

func drawManualRows(doc *fpdf.Fpdf, heading []string) {
	if doc.GetY()+minManualRows*manualRowHeight > tableBottom {
		startGroupPage(doc, heading)
		drawTableHeader(doc)
	}

	for y := doc.GetY(); y+manualRowHeight <= tableBottom; y += manualRowHeight {
		x := marginX
		for _, column := range columns {
			doc.Rect(x, y, column.width, manualRowHeight, "D")
			x += column.width
		}
	}
}

func formatDate(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}

	layouts := []string{
		"2006-01-02",
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"02.01.2006",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t.Format("02.01.2006")
		}
	}

	return value
}

func formatNumber(value *uint32) string {
	if value == nil {
		return ""
	}

	digits := strconv.FormatUint(uint64(*value), 10)

	var b strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(digit)
	}

	return b.String()
}
