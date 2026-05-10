package logger

import (
	"errors"
	"os"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

// Init инициализирует логгер
func Init(level string) {
	Log = logrus.New()
	Log.SetOutput(os.Stdout)

	Log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})

	SetLevel(level)
}

// SetLevel обновляет уровень логирования
func SetLevel(level string) {
	switch level {
	case "debug":
		Log.SetLevel(logrus.DebugLevel)
	case "info":
		Log.SetLevel(logrus.InfoLevel)
	case "warn":
		Log.SetLevel(logrus.WarnLevel)
	case "error":
		Log.SetLevel(logrus.ErrorLevel)
	default:
		Log.SetLevel(logrus.InfoLevel)
	}
}

// ErrorTechnical логирует и возвращает техническую ошибку
func ErrorTechnical(err error, msg string, fields logrus.Fields) error {
	if fields == nil {
		Log.WithError(err).Error(msg)
	} else {
		Log.WithFields(fields).WithError(err).Error(msg)
	}

	return errors.New(msg)
}

// ErrorBusiness логирует и возвращает бизнес-ошибку
func ErrorBusiness(msg string, fields logrus.Fields) error {
	if fields == nil {
		Log.Error(msg)
	} else {
		Log.WithFields(fields).Error(msg)
	}
	return errors.New(msg)
}

// Info логирует базовые сообщения
func Info(msg string, fields logrus.Fields) {
	if fields == nil {
		Log.Info(msg)
	} else {
		Log.WithFields(fields).Info(msg)
	}
}

// LogErrorTechnical логирует ошибку без возврата
func LogErrorTechnical(err error, msg string, fields logrus.Fields) {
	if fields == nil {
		Log.WithError(err).Error(msg)
	} else {
		Log.WithFields(fields).WithError(err).Error(msg)
	}
}
