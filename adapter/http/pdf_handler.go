package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mil-ast/odo24_mobile_backend/usecase"
)

type PdfController struct {
	service *usecase.ServiceBook
}

func NewPdfController(service *usecase.ServiceBook) *PdfController {
	return &PdfController{service: service}
}

func (ctrl *PdfController) GetServiceBookPDF(c *gin.Context) {
	userID := c.MustGet("userID").(uint64)
	carID := c.MustGet("carID").(uint64)

	pdfBytes, err := ctrl.service.Build(userID, carID)
	if err != nil {
		var stepErr *usecase.ServiceBookError
		if errors.As(err, &stepErr) {
			switch stepErr.Step {
			case "car":
				BindServiceErrorWithAbort(c, "ServiceBookPDFCarError", "Не удалось получить авто", stepErr.Err)
			case "groups":
				BindServiceErrorWithAbort(c, "ServiceBookPDFGroupsError", "Не удалось получить группы", stepErr.Err)
			case "services":
				BindServiceErrorWithAbort(c, "ServiceBookPDFServicesError", "Не удалось получить записи", stepErr.Err)
			default:
				BindServiceErrorWithAbort(c, "ServiceBookPDFBuildError", "Не удалось сформировать PDF", stepErr.Err)
			}
			return
		}
		BindServiceErrorWithAbort(c, "ServiceBookPDFBuildError", "Не удалось сформировать PDF", err)
		return
	}

	c.Header("Content-Disposition", `attachment; filename="service_book.pdf"`)
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}
