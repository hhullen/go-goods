package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"unsafe"
)

const (
	LevelLabel = "Level"
	infoTag    = "INFO"
	warnTag    = "WARNING"
	errorTag   = "ERROR"
	fatalTag   = "FATAL"
)

type Logger struct {
	log.Logger
}

func NewLogger(out io.Writer, prefix string) *Logger {
	l := &Logger{
		Logger: *log.New(out, prefix, log.Ltime+log.Ldate),
	}

	return l
}

func (l *Logger) InfoKV(message string, argsKV ...any) {
	argsKV = append(argsKV, LevelLabel, infoTag)
	l.Println(message, makeKVMessagesJSON(argsKV...))
}

func (l *Logger) WarnKV(message string, argsKV ...any) {
	argsKV = append(argsKV, LevelLabel, warnTag)
	l.Println(message, makeKVMessagesJSON(argsKV...))
}

func (l *Logger) ErrorKV(message string, argsKV ...any) {
	argsKV = append(argsKV, LevelLabel, errorTag)
	l.Println(message, makeKVMessagesJSON(argsKV...))
}

func (l *Logger) FatalKV(message string, argsKV ...any) {
	argsKV = append(argsKV, LevelLabel, fatalTag)
	l.Println(message, makeKVMessagesJSON(argsKV...))
}

func makeKVMessagesJSON(kvs ...any) string {
	if len(kvs) < 2 {
		return ""
	}

	msgs := map[string]string{}
	for i := 0; i < len(kvs)-1; i += 2 {
		msgs[fmt.Sprint(kvs[i])] = fmt.Sprint(kvs[i+1])
	}

	b, _ := json.Marshal(msgs)

	return unsafe.String(unsafe.SliceData(b), len(b))
}
