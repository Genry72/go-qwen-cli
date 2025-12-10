package qwencli

import (
	"fmt"
	"log"
	"os"
)

// Logger - интерфейс для логирования, позволяет пользователям использовать свой логгер
type Logger interface {
	// Debug выводит отладочное сообщение
	Debug(msg string, args ...interface{})

	// Info выводит информационное сообщение
	Info(msg string, args ...interface{})

	// Warn выводит предупреждающее сообщение
	Warn(msg string, args ...interface{})

	// Error выводит сообщение об ошибке
	Error(msg string, args ...interface{})
}

// NoOpLogger - пустой логгер, который ничего не выводит (используется по умолчанию)
type NoOpLogger struct{}

// Debug не выводит ничего
func (l *NoOpLogger) Debug(msg string, args ...interface{}) {}

// Info не выводит ничего
func (l *NoOpLogger) Info(msg string, args ...interface{}) {}

// Warn не выводит ничего
func (l *NoOpLogger) Warn(msg string, args ...interface{}) {}

// Error не выводит ничего
func (l *NoOpLogger) Error(msg string, args ...interface{}) {}

// DefaultLogger - простой логгер, который выводит сообщения в stdout/stderr
type DefaultLogger struct {
	// EnableDebug - включить отладочные сообщения
	EnableDebug bool

	infoLogger  *log.Logger
	warnLogger  *log.Logger
	errorLogger *log.Logger
	debugLogger *log.Logger
}

// NewDefaultLogger создает новый экземпляр DefaultLogger
func NewDefaultLogger(enableDebug bool) *DefaultLogger {
	return &DefaultLogger{
		EnableDebug: enableDebug,
		infoLogger:  log.New(os.Stdout, "[INFO] ", log.LstdFlags),
		warnLogger:  log.New(os.Stdout, "[WARN] ", log.LstdFlags),
		errorLogger: log.New(os.Stderr, "[ERROR] ", log.LstdFlags),
		debugLogger: log.New(os.Stdout, "[DEBUG] ", log.LstdFlags),
	}
}

// Debug выводит отладочное сообщение (только если EnableDebug = true)
func (l *DefaultLogger) Debug(msg string, args ...interface{}) {
	if l.EnableDebug {
		if len(args) > 0 {
			l.debugLogger.Printf(msg, args...)
		} else {
			l.debugLogger.Println(msg)
		}
	}
}

// Info выводит информационное сообщение
func (l *DefaultLogger) Info(msg string, args ...interface{}) {
	if len(args) > 0 {
		l.infoLogger.Printf(msg, args...)
	} else {
		l.infoLogger.Println(msg)
	}
}

// Warn выводит предупреждающее сообщение
func (l *DefaultLogger) Warn(msg string, args ...interface{}) {
	if len(args) > 0 {
		l.warnLogger.Printf(msg, args...)
	} else {
		l.warnLogger.Println(msg)
	}
}

// Error выводит сообщение об ошибке
func (l *DefaultLogger) Error(msg string, args ...interface{}) {
	if len(args) > 0 {
		l.errorLogger.Printf(msg, args...)
	} else {
		l.errorLogger.Println(msg)
	}
}

// SimpleLogger - минималистичный логгер без префиксов и временных меток
type SimpleLogger struct{}

// NewSimpleLogger создает новый экземпляр SimpleLogger
func NewSimpleLogger() *SimpleLogger {
	return &SimpleLogger{}
}

// Debug выводит отладочное сообщение
func (l *SimpleLogger) Debug(msg string, args ...interface{}) {
	if len(args) > 0 {
		fmt.Printf("[DEBUG] "+msg+"\n", args...)
	} else {
		fmt.Println("[DEBUG] " + msg)
	}
}

// Info выводит информационное сообщение
func (l *SimpleLogger) Info(msg string, args ...interface{}) {
	if len(args) > 0 {
		fmt.Printf("[INFO] "+msg+"\n", args...)
	} else {
		fmt.Println("[INFO] " + msg)
	}
}

// Warn выводит предупреждающее сообщение
func (l *SimpleLogger) Warn(msg string, args ...interface{}) {
	if len(args) > 0 {
		fmt.Printf("[WARN] "+msg+"\n", args...)
	} else {
		fmt.Println("[WARN] " + msg)
	}
}

// Error выводит сообщение об ошибке
func (l *SimpleLogger) Error(msg string, args ...interface{}) {
	if len(args) > 0 {
		fmt.Fprintf(os.Stderr, "[ERROR] "+msg+"\n", args...)
	} else {
		fmt.Fprintln(os.Stderr, "[ERROR] "+msg)
	}
}
