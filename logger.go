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

// 日志显示级别 logLevel
const (
	Debug logLevel = iota
	Info
	Warning
	Error
)

// 文件划分时间周期 divideLevel
const (
	Year   divideLevel = "2006"
	Month  divideLevel = "2006-01"
	Day    divideLevel = "2006-01-02"
	Hour   divideLevel = "2006-01-02-15"
	Minute divideLevel = "2006-01-02-15-04"
	Second divideLevel = "2006-01-02-15-04-05"
)

const fileSuffix = ".log"

type Logger interface {
	Debug(format string, a ...any)
	Info(format string, a ...any)
	Warning(format string, a ...any)
	Error(format string, a ...any)
	Close()
}

type FileLogger struct {
	fileObj   *os.File    // 文件对象
	showLevel logLevel    // 日志显示级别
	timeLevel divideLevel // 时间划分级别
}

type ConsoleLogger struct {
	showLevel logLevel // 日志显示级别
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
func NewFileLogger(dirPath string, lv logLevel, dv divideLevel) *FileLogger {
	if !isDir(dirPath) {
		panic("不是一个合法的路径")
	}
	fileName := time.Now().Format(string(dv)) + fileSuffix

	FullPath := filepath.Join(dirPath, fileName) //打开文件
	fp, err := os.OpenFile(FullPath, os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		panic(err.Error())
	}

	return &FileLogger{fp, lv, dv}
}

func NewConsoleLogger(lv logLevel) ConsoleLogger {
	return ConsoleLogger{lv}
}

func (fl *FileLogger) writeLog(level string, info *string) {
	// 获取文件各项信息
	fileStat, err := fl.fileObj.Stat()
	if err != nil {
		fmt.Println(err)
	}
	fullName := fl.fileObj.Name() //绝对路径
	fileName := fileStat.Name()   //文件名

	// 判断是否过了时间周期
	nt := time.Now().Format(string(fl.timeLevel))    //获取当前时间
	ft, _ := strings.CutSuffix(fileName, fileSuffix) //获取日志创建时间
	if nt != ft {                                    //过了时间周期，修改文件属性
		dirPath, _ := strings.CutSuffix(fullName, fileName) //所在目录
		fl.fileObj.Close()
		fp, err := os.OpenFile(filepath.Join(dirPath, nt+fileSuffix), os.O_CREATE|os.O_APPEND, 0644)
		if err != nil {
			panic(err.Error())
		}
		fl.fileObj = fp
	}

	//写入文件
	time := time.Now().Format("2006-01-02 15:04:05")
	fl.fileObj.WriteString(fmt.Sprintf("[%s][%s]:\t%s", time, level, *info+"\n"))
}

func (cl ConsoleLogger) writeLog(level string, info *string) {
	time := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s][%s]:\t%s", time, level, *info+"\n")
}

func (fl *FileLogger) Debug(format string, a ...any) {
	if fl.showLevel > Debug { //仅显示showLevel以上的日志等级
		return
	}
	info := fmt.Sprintf(format,a...)
	fl.writeLog("Debug", &info)
}

func (fl *FileLogger) Info(format string, a ...any) {
	if fl.showLevel > Info {
		return
	}
	info := fmt.Sprintf(format,a...)
	fl.writeLog("Info", &info)
}

func (fl *FileLogger) Warning(format string, a ...any) {
	if fl.showLevel > Warning {
		return
	}
	info := fmt.Sprintf(format,a...)
	fl.writeLog("Warning", &info)
}

func (fl *FileLogger) Error(format string, a ...any) {
	if fl.showLevel > Error {
		return
	}
	info := fmt.Sprintf(format,a...)
	fl.writeLog("Error", &info)
}

func (fl *FileLogger) Close() {
	fl.fileObj.Close()
}

func (cl ConsoleLogger) Debug(format string, a ...any) {
	if cl.showLevel > Debug { //仅显示showLevel以上的日志等级
		return
	}
	info := fmt.Sprintf(format,a...)
	cl.writeLog("Debug", &info)
}

func (cl ConsoleLogger) Info(format string, a ...any) {
	if cl.showLevel > Info {
		return
	}
	info := fmt.Sprintf(format,a...)
	cl.writeLog("Info", &info)
}

func (cl ConsoleLogger) Warning(format string, a ...any) {
	if cl.showLevel > Warning {
		return
	}
	info := fmt.Sprintf(format,a...)
	cl.writeLog("Warning", &info)
}

func (cl ConsoleLogger) Error(format string, a ...any) {
	if cl.showLevel > Error {
		return
	}
	info := fmt.Sprintf(format,a...)
	cl.writeLog("Error", &info)
}

func (cl ConsoleLogger) Close() {} // nil
