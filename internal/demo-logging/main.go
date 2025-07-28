package main

import (
	"context"
	"os"
	"time"

	"shared-module/pkg/logging"
)

func main() {
	logger := logging.New(logging.Config{
		Level:     logging.DEBUG,
		Output:    os.Stdout,
		Formatter: &logging.TextFormatter{},
	})

	logger.Debug("Debug log: useful for development, value=%d", 42)
	logger.Info("Info log: service started at %s", time.Now().Format(time.RFC3339))
	logger.Warn("Warning log: something might be wrong")
	logger.Error("Error log: failed to connect to DB")
	// logger.Fatal("Fatal log: unrecoverable error, exiting") // Uncomment to test exit

	// Structured fields
	logger.WithFields(map[string]interface{}{"user_id": 123, "action": "login"}).Info("User action logged")

	// JSON formatter
	jsonLogger := logging.New(logging.Config{
		Level:     logging.INFO,
		Output:    os.Stdout,
		Formatter: &logging.JSONFormatter{},
	})
	jsonLogger.Info("This is a JSON log", nil)

	// Context logger usage
	ctx := context.Background()
	ctx = logging.WithContext(ctx, logger)
	logging.FromContext(ctx).Info("Logging from context")

	// Hooks example (custom action on log)
	hookLogger := logging.New(logging.Config{
		Level:     logging.INFO,
		Output:    os.Stdout,
		Formatter: &logging.TextFormatter{},
	})
	hooked := logging.NewHookedLogger(hookLogger)
	hooked.AddHook(logging.HookFunc(func(entry *logging.LogEntry) {
		if entry.Level == logging.ERROR {
			os.Stderr.WriteString("[HOOK] Error detected: " + entry.Message + "\n")
		}
	}))
	hooked.Info("This is a normal log")
	hooked.Error("This triggers the hook!")

	// File rotation writer (logs to file per day)
	fileWriter, err := logging.NewFileWriter("./logs", "demo-logging")
	if err == nil {
		fileLogger := logging.New(logging.Config{
			Level:     logging.INFO,
			Output:    fileWriter,
			Formatter: &logging.TextFormatter{},
		})
		fileLogger.Info("This log goes to a file with rotation!")
		fileWriter.Close()
	}
}
