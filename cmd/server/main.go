package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fea360/backend/internal/wire"
	"github.com/fea360/backend/internal/migrations"
	"go.uber.org/zap"
)

func main() {
	ctx, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()

	// Инициализация сервера через Wire
	server, err := wire.InitializeServer(ctx)
	if err != nil {
		log.Fatalf("Failed to initialize server: %v", err)
	}

	server.Logger.Info("Starting FEA360 Backend (Go)",
		zap.Int("port", 30001),
		zap.String("version", "1.0.0"),
	)

	// Выполнить миграции базы данных до запуска сервисов
	if server != nil && server.Database != nil {
		runner := migrations.NewRunner(server.Database, migrations.List())
		if err := runner.Run(ctx); err != nil {
			server.Logger.Fatal("Migrations failed", zap.Error(err))
		}
	}

	// Запуск Cron обновления курсов (если Currency Service присутствует)
	var stopCron func()
	if server != nil && server.CurrencySvc != nil {
		stopCron = server.CurrencySvc.StartCron(ctx)
	}

	// (Опционально) Регистрация NATS RPC заглушек
	if server.NATSClient != nil && server.CurrencySvc != nil {
		_ = server.NATSClient.RegisterCurrencyRPC(server.CurrencySvc)
	}

	// Запуск HTTP сервера в горутине
	go func() {
		if err := server.HTTPServer.Start(); err != nil && err != http.ErrServerClosed {
			server.Logger.Fatal("HTTP server failed", zap.Error(err))
		}
	}()

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	server.Logger.Info("Shutting down...")

	// Корректное завершение работы
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if stopCron != nil {
		stopCron()
	}

	if err := server.HTTPServer.Shutdown(shutdownCtx); err != nil {
		server.Logger.Error("HTTP server shutdown error", zap.Error(err))
	}

	server.NATSClient.Close()
	server.WebSocketHub.Close()

	server.Logger.Info("Server stopped")
}

