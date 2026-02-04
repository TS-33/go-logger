package logger

import (
	// "errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

var wg sync.WaitGroup

type FileLogger struct {
	fileObj   *os.File     // 文件对象
	showLevel logLevel     // 日志显示级别
	timeLevel divideLevel  // 时间划分级别
	ch        chan *string // 通道通信

}

type ConsoleLogger struct {
	showLevel logLevel     // 日志显示级别
	ch        chan *string // 通道通信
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

	f := FileLogger{fp, lv, dv, make(chan *string, 16)}
	go f.writeLog()
	wg.Add(1)
	return &f
}

func NewConsoleLogger(lv logLevel) ConsoleLogger {
	c := ConsoleLogger{lv, make(chan *string, 16)}
	go c.writeLog()
	wg.Add(1)
	return c
}

func (fl *FileLogger) writeLog() {
	defer wg.Done()
	for info := range fl.ch {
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
		if nt != ft {                                    //过了时间周期,修改文件属性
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
		fl.fileObj.WriteString(fmt.Sprintf("[%s]%s", time, *info+"\n"))
	}
}

func (cl ConsoleLogger) writeLog() {
	defer wg.Done()
	for info := range cl.ch {
		time := time.Now().Format("2006-01-02 15:04:05")
		fmt.Printf("[%s]%s", time, *info+"\n")
	}
}

func (fl *FileLogger) Debug(format string, a ...any) {
	if fl.showLevel > Debug { //仅显示showLevel以上的日志等级
		return
	}
	info := "[Debug]:\t" + fmt.Sprintf(format, a...)
	fl.ch <- &info
}

func (fl *FileLogger) Info(format string, a ...any) {
	if fl.showLevel > Info {
		return
	}
	info := "[Info]:\t" + fmt.Sprintf(format, a...)
	fl.ch <- &info
}

func (fl *FileLogger) Warning(format string, a ...any) {
	if fl.showLevel > Warning {
		return
	}
	info := "[Warning]:\t" + fmt.Sprintf(format, a...)
	fl.ch <- &info
}

func (fl *FileLogger) Error(format string, a ...any) {
	if fl.showLevel > Error {
		return
	}
	info := "[Error]:\t" + fmt.Sprintf(format, a...)
	fl.ch <- &info
}

func (fl *FileLogger) Close() {
	close(fl.ch)
	wg.Wait()
	fl.fileObj.Close()
}

func (cl ConsoleLogger) Debug(format string, a ...any) {
	if cl.showLevel > Debug { //仅显示showLevel以上的日志等级
		return
	}
	info := "[Debug]:\t" + fmt.Sprintf(format, a...)
	cl.ch <- &info
}

func (cl ConsoleLogger) Info(format string, a ...any) {
	if cl.showLevel > Info {
		return
	}
	info := "[Info]:\t" + fmt.Sprintf(format, a...)
	cl.ch <- &info
}

func (cl ConsoleLogger) Warning(format string, a ...any) {
	if cl.showLevel > Warning {
		return
	}
	info := "[Warning]:\t" + fmt.Sprintf(format, a...)
	cl.ch <- &info
}

func (cl ConsoleLogger) Error(format string, a ...any) {
	if cl.showLevel > Error {
		return
	}
	info := "[Error]:\t" + fmt.Sprintf(format, a...)
	cl.ch <- &info
}

func (cl ConsoleLogger) Close() {
	close(cl.ch)
	wg.Wait()
}
