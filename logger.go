package logger

import (
	// "errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 日志显示级别
const (
	Debug uint8 = iota
	Info
	Warning
	Error
)

// 文件划分时间周期
const (
	Year   string = "2006"
	Month  string = "2006-01"
	Day    string = "2006-01-02"
	Hour   string = "2006-01-02-15"
	Minute string = "2006-01-02-15-04"
	Second string = "2006-01-02-15-04-05"
)

const fileSuffix = ".log"

type Logger struct {
	dirPath   string // 文件所在目录
	fileName  string // 文件名  2006010215.log
	showLevel uint8  // 日志显示级别
	timeLevel string // 时间划分级别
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
func NewLogger(dirPath string, showLevel uint8, timeLevel string) Logger {
	if !isDir(dirPath) {
		panic("不是一个合法的路径")
	}
	fileName := time.Now().Format(timeLevel) + fileSuffix
	return Logger{dirPath, fileName, showLevel, timeLevel}
}

func writeLog(l Logger, level, format string, a ...any) {
	nt := time.Now().Format(l.timeLevel) //获取当前时间
	ft,_ := strings.CutSuffix(l.fileName, fileSuffix)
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

func (l Logger) Debug(format string, a ...any) {
	if l.showLevel > Debug { //仅显示showLevel以上的日志等级
		return
	}
	writeLog(l, "Debug", format, a...)
}

func (l Logger) Info(format string, a ...any) {
	if l.showLevel > Info {
		return
	}
	writeLog(l, "Info", format, a...)
}

func (l Logger) Warning(format string, a ...any) {
	if l.showLevel > Warning {
		return
	}
	writeLog(l, "Warning", format, a...)
}

func (l Logger) Error(format string, a ...any) {
	if l.showLevel > Error {
		return
	}
	writeLog(l, "Error", format, a...)
}
