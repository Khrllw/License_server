package app

import (
	"LicenseService/internal/adapters/handlers"
	"LicenseService/internal/adapters/repositories"
	"LicenseService/internal/config"
	"LicenseService/internal/middleware/logging"
	"LicenseService/internal/middleware/swagger"
	"LicenseService/internal/usecases"
	"context"
	"errors"
	"fmt"
	"go.uber.org/fx"
	"log"
	"net/http"
	"strings"
)

func New() *fx.App {
	return fx.New(
		fx.Provide(
			config.LoadConfig,
		),
		LoggingModule,
		RepositoryModule,
		UsecaseModule,
		HttpsServerModule,
	)
}

func ProvideLoggers(cfg *config.Config) *logging.Logger {
	loggerCfg := &logging.Config{
		Enabled:    cfg.Logging.Enable,
		Level:      cfg.Logging.Level,
		LogsDir:    cfg.Logging.LogsDir,
		SavingDays: intToUint(cfg.Logging.SavingDays),
	}

	logger := logging.NewLogger(loggerCfg, "APP", cfg.App.Version)
	return logger
}

var LoggingModule = fx.Module("logging_module",
	fx.Provide(
		ProvideLoggers,
	),
	fx.Invoke(func(l *logging.Logger) {
		l.Info("Logging system initialized")
	}),
)

// InvokeHttpsServer запускает HTTP-сервер
func InvokeHttpsServer(lc fx.Lifecycle, h http.Handler, cfg *config.Config) {
	server := &http.Server{
		Addr:    ":443", // обычно HTTPS на 443, но для теста можно 8443
		Handler: h,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				log.Println("Starting HTTPS server on", server.Addr)
				// ListenAndServeTLS требует путь к сертификату и ключу
				if err := server.ListenAndServeTLS(cfg.Server.TLSCertFile, cfg.Server.TLSKeyFile); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Printf("HTTPS server failed: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Println("Shutting down HTTPS server...")
			return server.Shutdown(ctx)
		},
	})
}

// Swagger-конфигуратор
func NewSwaggerConfig(cfg *config.Config) *swagger.Config {
	return &swagger.Config{
		Enabled: true,
		Path:    "/swagger",
	}
}

var HttpsServerModule = fx.Module("https_server_module",
	fx.Provide(
		NewSwaggerConfig,
		handlers.NewHandler,
		handlers.ProvideRouter,
	),
	fx.Invoke(InvokeHttpsServer),
)

var RepositoryModule = fx.Module("repository_module",
	fx.Provide(repositories.NewRepository),
)

var UsecaseModule = fx.Module("usecases_module",
	fx.Provide(usecases.NewUsecases),
)

func InvokeSwaggerRedirect(lc fx.Lifecycle, cfg *config.Config) {
	redirectHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/swagger" || strings.HasPrefix(r.URL.Path, "/swagger/") {
			target := fmt.Sprintf("https://%s%s", r.Host, r.URL.RequestURI())
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		// Для остальных путей можно вернуть 404
		http.NotFound(w, r)
	})

	server := &http.Server{
		Addr:    ":8080", // HTTP порт для редиректа
		Handler: redirectHandler,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				log.Println("Starting HTTP redirect server for Swagger on :8080")
				if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Fatalf("Swagger HTTP redirect failed: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Println("Shutting down Swagger HTTP redirect server...")
			return server.Shutdown(ctx)
		},
	})
}

func intToUint(c int) uint {
	if c < 0 {
		panic([2]any{"a negative number", c})
	}
	return uint(c)
}
