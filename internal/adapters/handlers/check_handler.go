package handlers

import (
	"LicenseService/internal/domain/models"
	_ "LicenseService/pkg/swagger"
	"github.com/gin-gonic/gin"
	_ "github.com/google/uuid"
	"net/http"
)

// CheckLicense проверяет состояние лицензии
// @Summary Проверка лицензии
// @Description Проверяет лицензионный ключ и количество используемых объектов
// @Tags User
// @Accept json
// @Produce json
// @Param input body models.CheckLicenseRequest true "Данные для проверки лицензии"
// @Success 200 {object} models.CheckLicenseResponse "Результат проверки лицензии"
// @Failure 400 {object} swagger.IncorrectFormatError "Неверный формат запроса"
// @Failure 404 {object} swagger.NotFoundError "Лицензия не найдена"
// @Failure 500 {object} swagger.InternalServerError "Внутренняя ошибка сервера"
// @Router /check [post]
func (h *Handler) CheckLicense(c *gin.Context) {
	var req models.CheckLicenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.BadRequest(c, err)
		return
	}

	resp, appErr := h.usecase.CheckLicense(req)
	if appErr != nil {
		h.ErrorResponse(c, appErr.Err, appErr.Code, appErr.Message, appErr.IsUserFacing)
		return
	}

	c.JSON(http.StatusOK, resp)
}
