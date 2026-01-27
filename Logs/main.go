package main

import (
	logging "Logs/Logging"
	"context"
	"log"
	"log/slog"
)

func main() {
	file, err := logging.Init()
	if err != nil {
		panic(err)
	}
	defer file.Close()
	logging.CustomLogger().Info("custom info")
	logging.CustomLogger().Debug("custom debug")
	logging.CustomLogger().Warn("custom warn")
	slog.LogAttrs(
		context.Background(),
		slog.LevelInfo,
		"Info Message",
	)
	slog.Info("Logged smth inside main func with slog")
	log.Println("Logged smth inside main func with log")
	slog.Debug("Debug message", "key1", "value1", "key2", "value2")
}
