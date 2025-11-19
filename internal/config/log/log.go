package log

import (
	"strings"
	"sync"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	gormlogger "gorm.io/gorm/logger"
)

type Config struct {
	Level             string   `mapstructure:"level"`
	Encoding          string   `mapstructure:"encoding"`
	Development       bool     `mapstructure:"development"`
	DisableCaller     bool     `mapstructure:"disable_caller"`
	DisableStacktrace bool     `mapstructure:"disable_stacktrace"`
	StacktraceLevel   string   `mapstructure:"stacktrace_level"`
	OutputPaths       []string `mapstructure:"output_paths"`
	ErrorOutputPaths  []string `mapstructure:"error_output_paths"`
}

func Load() *Config {
	var cfg Config
	if sub := viper.Sub("logger"); sub != nil {
		_ = sub.Unmarshal(&cfg)
	}
	return &cfg
}

var (
	globalLogger *zap.Logger
	once         sync.Once
)

func Init(cfg *Config) *zap.Logger {
	if cfg == nil {
		cfg = &Config{}
	}
	once.Do(func() {
		globalLogger = buildLogger(cfg)
		_ = zap.ReplaceGlobals(globalLogger)
		_ = zap.RedirectStdLog(globalLogger)
	})
	return globalLogger
}

func SetUp(cfg *Config) gormlogger.Writer {
	return &zapWriter{sugar: Init(cfg).Named("gorm").Sugar()}
}

type zapWriter struct {
	sugar *zap.SugaredLogger
}

func (w *zapWriter) Printf(msg string, args ...interface{}) {
	if w.sugar != nil {
		w.sugar.Infof(msg, args...)
	}
}

func buildLogger(cfg *Config) *zap.Logger {
	zapCfg := zap.Config{
		Level:            zap.NewAtomicLevelAt(parseLevel(cfg.Level)),
		Development:      cfg.Development,
		Encoding:         cfg.Encoding,
		EncoderConfig:    encoderConfig(),
		OutputPaths:      cfg.OutputPaths,
		ErrorOutputPaths: cfg.ErrorOutputPaths,
	}
	var opts []zap.Option
	if !cfg.DisableCaller {
		opts = append(opts, zap.AddCaller())
	}
	if !cfg.DisableStacktrace {
		opts = append(opts, zap.AddStacktrace(parseLevel(cfg.StacktraceLevel)))
	}
	logger, err := zapCfg.Build(opts...)
	if err != nil {
		panic(err)
	}
	return logger
}

func encoderConfig() zapcore.EncoderConfig {
	return zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
	}
}

func parseLevel(level string) zapcore.Level {
	lvl := zapcore.InfoLevel
	if err := lvl.Set(strings.ToLower(level)); err != nil {
		return zapcore.InfoLevel
	}
	return lvl
}
