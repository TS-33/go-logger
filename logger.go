package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LogLevel represents the severity level of a log message.
type LogLevel uint8

// DivideLevel represents the time granularity for log file rotation.
type DivideLevel string

// Log level constants.
const (
	TRACE LogLevel = iota
	DEBUG
	INFO
	WARN
	ERROR
)

// Time division constants for file rotation.
const (
	YEAR   DivideLevel = "2006"
	MONTH  DivideLevel = "2006-01"
	DAY    DivideLevel = "2006-01-02"
	HOUR   DivideLevel = "2006-01-02-15"
	MINUTE DivideLevel = "2006-01-02-15-04"
	SECOND DivideLevel = "2006-01-02-15-04-05"
)

const fileSuffix = ".log"

// Logger defines the logging interface.
type Logger interface {
	Trace(format string, a ...any)
	Debug(format string, a ...any)
	Info(format string, a ...any)
	Warn(format string, a ...any)
	Error(format string, a ...any)
	Close()
}

// FileLogger writes logs to a file with time-based rotation.
type FileLogger struct {
	fileObj   *os.File
	showLevel LogLevel
	timeLevel DivideLevel
}

// ConsoleLogger writes logs to stdout.
type ConsoleLogger struct {
	showLevel LogLevel
}

// isDir reports whether path exists and is a directory.
func isDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// NewFileLogger creates a file logger with time-based file rotation.
// dirPath is the log directory; lv is the minimum log level; dv is the time division.
func NewFileLogger(dirPath string, lv LogLevel, dv DivideLevel) *FileLogger {
	if !isDir(dirPath) {
		panic("not a valid directory path")
	}
	fileName := time.Now().Format(string(dv)) + fileSuffix

	FullPath := filepath.Join(dirPath, fileName)
	fp, err := os.OpenFile(FullPath, os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		panic(err.Error())
	}

	return &FileLogger{fp, lv, dv}
}

// NewConsoleLogger creates a console logger with the given minimum level.
func NewConsoleLogger(lv LogLevel) ConsoleLogger {
	return ConsoleLogger{lv}
}

// writeLog writes a formatted log line to the file logger.
func (fl *FileLogger) writeLog(level string, info *string) {
	fileStat, err := fl.fileObj.Stat()
	if err != nil {
		fmt.Println(err)
	}
	fullName := fl.fileObj.Name()
	fileName := fileStat.Name()

	// Check if the time period has passed, rotate if needed.
	nt := time.Now().Format(string(fl.timeLevel))
	ft, _ := strings.CutSuffix(fileName, fileSuffix)
	if nt != ft {
		dirPath, _ := strings.CutSuffix(fullName, fileName)
		fl.fileObj.Close()
		fp, err := os.OpenFile(filepath.Join(dirPath, nt+fileSuffix), os.O_CREATE|os.O_APPEND, 0644)
		if err != nil {
			panic(err.Error())
		}
		fl.fileObj = fp
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	fl.fileObj.WriteString(fmt.Sprintf("[%s][%s]:\t%s", now, level, *info+"\n"))
}

// writeLog writes a formatted log line to stdout.
func (cl ConsoleLogger) writeLog(level string, info *string) {
	now := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s][%s]:\t%s", now, level, *info+"\n")
}

// Trace logs a formatted TRACE-level message.
func (fl *FileLogger) Trace(format string, a ...any) {
	if fl.showLevel > TRACE {
		return
	}
	info := fmt.Sprintf(format, a...)
	fl.writeLog("Trace", &info)
}

// Debug logs a formatted DEBUG-level message.
func (fl *FileLogger) Debug(format string, a ...any) {
	if fl.showLevel > DEBUG {
		return
	}
	info := fmt.Sprintf(format, a...)
	fl.writeLog("Debug", &info)
}

// Info logs a formatted INFO-level message.
func (fl *FileLogger) Info(format string, a ...any) {
	if fl.showLevel > INFO {
		return
	}
	info := fmt.Sprintf(format, a...)
	fl.writeLog("Info", &info)
}

// Warn logs a formatted WARN-level message.
func (fl *FileLogger) Warn(format string, a ...any) {
	if fl.showLevel > WARN {
		return
	}
	info := fmt.Sprintf(format, a...)
	fl.writeLog("Warn", &info)
}

// Error logs a formatted ERROR-level message.
func (fl *FileLogger) Error(format string, a ...any) {
	if fl.showLevel > ERROR {
		return
	}
	info := fmt.Sprintf(format, a...)
	fl.writeLog("Error", &info)
}

// Close closes the underlying file handle.
func (fl *FileLogger) Close() {
	fl.fileObj.Close()
}

// Trace logs a formatted TRACE-level message to console.
func (cl ConsoleLogger) Trace(format string, a ...any) {
	if cl.showLevel > TRACE {
		return
	}
	info := fmt.Sprintf(format, a...)
	cl.writeLog("Trace", &info)
}

// Debug logs a formatted DEBUG-level message to console.
func (cl ConsoleLogger) Debug(format string, a ...any) {
	if cl.showLevel > DEBUG {
		return
	}
	info := fmt.Sprintf(format, a...)
	cl.writeLog("Debug", &info)
}

// Info logs a formatted INFO-level message to console.
func (cl ConsoleLogger) Info(format string, a ...any) {
	if cl.showLevel > INFO {
		return
	}
	info := fmt.Sprintf(format, a...)
	cl.writeLog("Info", &info)
}

// Warn logs a formatted WARN-level message to console.
func (cl ConsoleLogger) Warn(format string, a ...any) {
	if cl.showLevel > WARN {
		return
	}
	info := fmt.Sprintf(format, a...)
	cl.writeLog("Warn", &info)
}

// Error logs a formatted ERROR-level message to console.
func (cl ConsoleLogger) Error(format string, a ...any) {
	if cl.showLevel > ERROR {
		return
	}
	info := fmt.Sprintf(format, a...)
	cl.writeLog("Error", &info)
}

// Close is a no-op for ConsoleLogger.
func (cl ConsoleLogger) Close() {}
