package logger

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/config"
	"io"
	"os"
	"strings"
	"sync"
)

var (
	instance logrus.FieldLogger
	once     sync.Once
	initErr  error
)

func GetLogger(cfg *config.Config) (logrus.FieldLogger, error) {
	once.Do(func() {
		instance, initErr = newLogger(cfg.GrpcServer.LogLevel)
	})

	if initErr != nil {
		return nil, initErr
	}

	return instance, nil
}

func newLogger(logLevel string) (logrus.FieldLogger, error) {
	log := logrus.New()

	level, err := logrus.ParseLevel(strings.ToLower(logLevel))
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	logFile, err := os.OpenFile("./internal/storage/logs/app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	multiWriter := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multiWriter)
	log.SetFormatter(&CustomFormatter{})

	return log, nil
}

type CustomFormatter struct{}

func (c *CustomFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	return []byte(
		fmt.Sprintf("[%s] %s: %s\n", entry.Time.Format("2006-01-02 15:04:05"), entry.Level, entry.Message)), nil
}
