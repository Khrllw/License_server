package handlers

import (
	"LicenseService/internal/domain/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

// GenerateLicense генерирует новую лицензию (админ)
// @Summary Генерация лицензии
// @Description Генерирует лицензию для системы
// @Tags Admin
// @Accept json
// @Produce json
// @Param X-Admin-Token header string true "Админ токен"
// @Param input body models.GenerateLicenseRequest true "Данные для генерации лицензии"
// @Success 200 {object} models.GenerateLicenseResponse "Сгенерированная лицензия"
// @Failure 400 {object} swagger.IncorrectFormatError "Неверный формат запроса"
// @Failure 401 {object} swagger.UnauthorizedError "Нет доступа"
// @Failure 500 {object} swagger.InternalServerError "Внутренняя ошибка сервера"
// @Router /admin/generate [post]
func (h *Handler) GenerateLicense(c *gin.Context) {
	adminToken := c.GetHeader("X-Admin-Token")
	if appErr := h.usecase.ValidateAdminToken(adminToken); appErr != nil {
		h.ErrorResponse(c, appErr.Err, appErr.Code, appErr.Message, appErr.IsUserFacing)
		return
	}

	var req models.GenerateLicenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.BadRequest(c, err)
		return
	}

	resp, appErr := h.usecase.GenerateLicense(req)
	if appErr != nil {
		h.ErrorResponse(c, appErr.Err, appErr.Code, appErr.Message, appErr.IsUserFacing)
		return
	}

	c.JSON(http.StatusOK, resp)
}
