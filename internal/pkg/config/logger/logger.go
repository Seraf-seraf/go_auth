package logger

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"io"
	"os"
	"strings"
	"sync"
)

var (
	instance *logrus.Logger
	once     sync.Once
)

func GetLogger(cfg *config.Config) *logrus.Logger {
	once.Do(func() {
		instance = newLogger(cfg.LogLevel)
	})

	return instance
}

func newLogger(logLevel string) *logrus.Logger {
	logger := logrus.New()

	level, err := logrus.ParseLevel(strings.ToLower(logLevel))
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	logFile, err := os.OpenFile("./internal/storage/logs/app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		logger.Fatal(err)
		return nil
	}

	multiWriter := io.MultiWriter(os.Stdout, logFile)
	logger.SetOutput(multiWriter)

	logger.SetFormatter(&CustomFormatter{})

	logger.Println("Логгер создан")

	return logger
}

type CustomFormatter struct{}

func (c *CustomFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	return []byte(
		fmt.Sprintf("[%s] %s: %s\n", entry.Time.Format("2006-01-02 15:04:05"), entry.Level, entry.Message)), nil
}
