package debug

import (
	"log"
	"os"
)

type Logger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	debugLogger *log.Logger
}

var globalLogger *Logger

func init() {
	globalLogger = &Logger{
		infoLogger:  log.New(os.Stdout, "[INFO] ", log.Ldate|log.Ltime|log.Lshortfile),
		errorLogger: log.New(os.Stderr, "[ERROR] ", log.Ldate|log.Ltime|log.Lshortfile),
		debugLogger: log.New(os.Stdout, "[DEBUG] ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

func Info(format string, v ...interface{}) {
	globalLogger.infoLogger.Printf(format, v...)
}

func Error(format string, v ...interface{}) {
	globalLogger.errorLogger.Printf(format, v...)
}

func Debug(format string, v ...interface{}) {
	globalLogger.debugLogger.Printf(format, v...)
}
