package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

func (l Level) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

type Logger struct {
	level    Level
	file     *os.File
	logger   *log.Logger
	stateDir string
}

func NewLogger(stateDir string, level Level) (*Logger, error) {
	if err := os.MkdirAll(stateDir, 0755); err != nil {
		return nil, err
	}
	
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	logPath := filepath.Join(stateDir, fmt.Sprintf("update_%s.log", timestamp))
	
	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	
	multiWriter := io.MultiWriter(os.Stdout, file)
	logger := log.New(multiWriter, "", 0)
	
	return &Logger{
		level:    level,
		file:     file,
		logger:   logger,
		stateDir: stateDir,
	}, nil
}

func (l *Logger) Close() error {
	return l.file.Close()
}

func (l *Logger) log(level Level, format string, args ...interface{}) {
	if level < l.level {
		return
	}
	
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	logLine := fmt.Sprintf("[%s] %s: %s", timestamp, level.String(), message)
	
	l.logger.Println(logLine)
}

func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

func (l *Logger) LogOperationStart(name, description string) {
	l.Info("Starting operation: %s - %s", name, description)
}

func (l *Logger) LogOperationSuccess(name string, duration time.Duration) {
	l.Info("Operation completed successfully: %s (took %v)", name, duration)
}

func (l *Logger) LogOperationFailure(name string, err error, duration time.Duration) {
	l.Error("Operation failed: %s - %v (took %v)", name, err, duration)
}

func (l *Logger) LogRetryAttempt(operation string, attempt, maxAttempts int) {
	l.Warn("Retry attempt %d/%d for operation: %s", attempt, maxAttempts, operation)
}