package logger

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
)

var log *logrus.Logger
var logFile *os.File

func Init(logLevel string) *logrus.Logger {
	log = logrus.New()
	
	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	})

	// Create logs directory
	logsDir := "logs"
	os.MkdirAll(logsDir, 0755)

	// Open log file
	logPath := filepath.Join(logsDir, "honeypot.log")
	var err2 error
	logFile, err2 = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err2 == nil {
		log.SetOutput(logFile)
	}

	return log
}

func LogAttack(event interface{}) {
	if logFile != nil {
		data, err := json.Marshal(event)
		if err == nil {
			logFile.Write(data)
			logFile.WriteString("\n")
		}
	}
	log.WithFields(logrus.Fields{
		"event": event,
	}).Info("attack_detected")
}

func Close() {
	if logFile != nil {
		logFile.Close()
	}
}
