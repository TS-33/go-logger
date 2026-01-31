package logger

import (
	// "errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type logLevel uint8
type divideLevel string

// 日志显示级别
const (
	Debug logLevel = iota
	Info
	Warning
	Error
)

// 文件划分时间周期
const (
	Year   divideLevel = "2006"
	Month  divideLevel = "2006-01"
	Day    divideLevel = "2006-01-02"
	Hour   divideLevel = "2006-01-02-15"
	Minute divideLevel = "2006-01-02-15-04"
	Second divideLevel = "2006-01-02-15-04-05"
)

const fileSuffix = ".log"

type FileLogger struct {
	dirPath   string      // 文件所在目录
	fileName  string      // 文件名  2006010215.log
	showLevel logLevel       // 日志显示级别
	timeLevel divideLevel // 时间划分级别
}

type ConsoleLoger struct {
	stdPipe *os.File
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// 初始化日志对象
//
//	dirPath:日志存放目录  showLevel:日志展示级别  timelevel:文件划分周期
//	 低于showLevel等级的日志不会显示
func NewFileLogger(dirPath string, showLevel logLevel, timeLevel divideLevel) FileLogger {
	if !isDir(dirPath) {
		panic("不是一个合法的路径")
	}
	fileName := time.Now().Format(string(timeLevel)) + fileSuffix
	return FileLogger{dirPath, fileName, showLevel, timeLevel}
}

func writeLog(l FileLogger, level, format string, a ...any) {
	nt := time.Now().Format(string(l.timeLevel)) //获取当前时间
	ft, _ := strings.CutSuffix(l.fileName, fileSuffix)
	if nt != ft { //修改文件属性
		l.fileName = nt + fileSuffix
	}
	filePath := filepath.Join(l.dirPath, l.fileName) //打开文件
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		panic(err.Error())
	}
	defer f.Close()

	info := fmt.Sprintf(format, a...) //写入信息
	time := time.Now().Format("2006-01-02 15:04:05")
	f.WriteString(fmt.Sprintf("[%s][%s]:\t%s", time, level, info+"\n"))
}

func (l FileLogger) Debug(format string, a ...any) {
	if l.showLevel > Debug { //仅显示showLevel以上的日志等级
		return
	}
	writeLog(l, "Debug", format, a...)
}

func (l FileLogger) Info(format string, a ...any) {
	if l.showLevel > Info {
		return
	}
	writeLog(l, "Info", format, a...)
}

func (l FileLogger) Warning(format string, a ...any) {
	if l.showLevel > Warning {
		return
	}
	writeLog(l, "Warning", format, a...)
}

func (l FileLogger) Error(format string, a ...any) {
	if l.showLevel > Error {
		return
	}
	writeLog(l, "Error", format, a...)
}
