package logger

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

var log *logrus.Logger
var logFile *os.File
var logMu sync.Mutex
var logSize int64
var maxLogSize int64 = 10 * 1024 * 1024 // 10MB max log size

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
		// Get current file size
		if stat, err := logFile.Stat(); err == nil {
			logSize = stat.Size()
		}
		log.SetOutput(logFile)
	}

	// Start log rotation check
	go rotateLogs()

	return log
}

func rotateLogs() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		logMu.Lock()
		if logFile != nil && logSize > maxLogSize {
			// Rotate log
			logFile.Close()
			
			// Rename current log
			logPath := filepath.Join("logs", "honeypot.log")
			rotatedPath := filepath.Join("logs", "honeypot.log.old")
			os.Rename(logPath, rotatedPath)
			
			// Remove old rotated log if it exists
			oldPath := filepath.Join("logs", "honeypot.log.old.old")
			os.Remove(oldPath)
			
			// Open new log file
			var err error
			logFile, err = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
			if err == nil {
				logSize = 0
				log.SetOutput(logFile)
			}
		}
		logMu.Unlock()
	}
}

func LogAttack(event interface{}) {
	logMu.Lock()
	defer logMu.Unlock()
	
	if logFile != nil {
		data, err := json.Marshal(event)
		if err == nil {
			n, _ := logFile.Write(data)
			logSize += int64(n)
			logFile.WriteString("\n")
			logSize += 1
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
