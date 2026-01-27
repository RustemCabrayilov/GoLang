package logging

import (
	"io"
	"log/slog"
	"os"
)

var logger *slog.Logger

func Init() (*os.File, error) {
	file, err := os.Create("Docs/app.log")
	if err != nil {
		panic(err)
	}
	multiWriter:=	io.MultiWriter(file,os.Stdout)
	logger = slog.New(slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)
	return file, err
}
func CustomLogger() *slog.Logger {
	child := logger.WithGroup("request").
		With(slog.String("method", "GET"),
			slog.String("key1", "value1"))
	return child
}
