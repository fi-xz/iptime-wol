package main

import (
	"fmt"
	"log"
	"os"
)

// LogLevel represents the severity of a log message
type LogLevel int

const (
	// LevelDebug is for detailed debugging information
	LevelDebug LogLevel = iota
	// LevelInfo is for general informational messages
	LevelInfo
	// LevelWarn is for warning messages
	LevelWarn
	// LevelError is for error messages
	LevelError
	// LevelFatal is for fatal errors that terminate the program
	LevelFatal
)

var (
	// currentLogLevel controls which log messages are displayed
	currentLogLevel = LevelInfo
	// logger is the standard logger instance
	logger = log.New(os.Stderr, "", log.LstdFlags)
)

// SetLogLevel sets the minimum log level to display
func SetLogLevel(level LogLevel) {
	currentLogLevel = level
}

// logMessage logs a message at the specified level
func logMessage(level LogLevel, prefix, format string, args ...any) {
	if level < currentLogLevel {
		return
	}

	message := fmt.Sprintf(format, args...)
	logger.Printf("[%s] %s", prefix, message)

	if level == LevelFatal {
		os.Exit(1)
	}
}

// Debug logs a debug message
func Debug(format string, args ...any) {
	logMessage(LevelDebug, "DEBUG", format, args...)
}

// Info logs an informational message
func Info(format string, args ...any) {
	logMessage(LevelInfo, "INFO", format, args...)
}

// Warn logs a warning message
func Warn(format string, args ...any) {
	logMessage(LevelWarn, "WARN", format, args...)
}

// Error logs an error message
func Error(format string, args ...any) {
	logMessage(LevelError, "ERROR", format, args...)
}

// Fatal logs a fatal message and exits the program
func Fatal(format string, args ...any) {
	logMessage(LevelFatal, "FATAL", format, args...)
}

// LogError logs an error with context and returns a wrapped error
func LogError(err error, context string) error {
	if err == nil {
		return nil
	}
	wrappedErr := fmt.Errorf("%s: %w", context, err)
	Error("%s: %v", context, err)
	return wrappedErr
}

// LogErrorf logs a formatted error with context and returns a wrapped error
func LogErrorf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	context := fmt.Sprintf(format, args...)
	return LogError(err, context)
}
