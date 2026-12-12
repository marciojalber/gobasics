package audit

import (
	"log"
	"os"
)

type Logger struct {
	Logger  *log.Logger
	Info    *log.Logger
	Warning *log.Logger
	Error   *log.Logger
}

var logger Logger
var version = "0.0.0"

func init() {
	logger = Logger{
		Info:    log.New(os.Stdout, "", log.Lmicroseconds|log.LUTC),
		Warning: log.New(os.Stdout, "", log.Lmicroseconds|log.LUTC),
		Error:   log.New(os.Stdout, "", log.Lmicroseconds|log.LUTC),
	}
}

func SetVersion(s string) {
	version = s
}

func Info(s string) {
	logger.Info.Println("l:INFO   ", "v:"+version, "m:"+s)
}

func Warning(s string) {
	logger.Warning.Println("l:WARNING", "v:"+version, "m:"+s)
}

func Error(s string) {
	logger.Error.Println("l:ERROR  ", "v:"+version, "m:"+s)
}
