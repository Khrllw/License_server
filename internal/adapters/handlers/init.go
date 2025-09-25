package handlers

import (
	"LicenseService/internal/config"
	"LicenseService/internal/interfaces"
	"LicenseService/internal/middleware/logging"
	"LicenseService/internal/middleware/swagger"
	"github.com/gin-gonic/gin"
	_ "github.com/swaggo/files"
	"net/http"
)

type Handler struct {
	logger  *logging.Logger
	usecase interfaces.Usecases
}

// NewHandler создает новый экземпляр Handler со всеми зависимостями
func NewHandler(usecase interfaces.Usecases, parentLogger *logging.Logger) *Handler {
	handlerLogger := parentLogger.WithPrefix("HANDLER")
	handlerLogger.Info("Handler initialized",
		"component", "GENERAL",
	)
	return &Handler{
		logger:  handlerLogger,
		usecase: usecase,
		//service: service,
	}
}

// ProvideRouter создает и настраивает маршруты
func ProvideRouter(h *Handler, cfg *config.Config, swagCfg *swagger.Config) http.Handler {
	gin.SetMode(cfg.App.GinMode)
	r := gin.Default()

	// Swagger-роутер
	swagger.Setup(r, swagCfg)

	// LoggerMiddleware
	r.Use(LoggingMiddleware(h.logger))

	// Общая группа для API
	baseRouter := r.Group("/api/v1")
	baseRouter.POST("/check", h.CheckLicense)

	// Общая группа для API
	adminRouter := baseRouter.Group("/admin")
	adminRouter.POST("/generate", h.GenerateLicense)

	return r
}
