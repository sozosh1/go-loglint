package a

import (
	"log/slog"

	"go.uber.org/zap"
)

func slogCases(logger *slog.Logger) {
	slog.Info("Starting server")            // want "log message should start with a lowercase letter"
	slog.Info("запуск сервера")             // want "log message should contain only English letters"
	slog.Info("server started!")            // want "log message should not contain special symbols or emoji"
	slog.Info("user password: " + "secret") // want "log message may contain sensitive data"
	logger.Error("Failed to connect")       // want "log message should start with a lowercase letter"
	logger.Info("token validated")
}

func zapCases(logger *zap.Logger) {
	logger.Warn("Warning happened")      // want "log message should start with a lowercase letter"
	logger.Error("connection failed!!!") // want "log message should not contain special symbols or emoji"
	logger.Info("token: " + "abc")       // want "log message may contain sensitive data"
	logger.Info("server started")
}
