package getters

import (
	"runtime"
	"strings"
)

const (
	arrow = "->"
)

func GetFuncNameWithCaller() string {
	return getCallers(2)
}

func GetFuncName() string {
	return getCallers(1)
}

func getCallers(n int) string {
	pc := make([]uintptr, n)
	callers := runtime.Callers(3, pc)
	if callers == 0 {
		return "unknown"
	}

	frames := runtime.CallersFrames(pc[:callers])

	names := []string{}
	length := 0

	frame, more := frames.Next()
	oneName := shortLibName(frame.Function)
	names = append(names, oneName)
	length += len(oneName)

	for more {
		frame, more = frames.Next()
		oneName = shortLibName(frame.Function)
		names = append(names, oneName)
		length += len(arrow) + len(oneName)
	}

	name := strings.Builder{}
	name.Grow(length)
	name.WriteString(names[len(names)-1])

	for i := len(names) - 2; i >= 0; i-- {
		name.WriteString(arrow)
		name.WriteString(names[i])
	}

	return name.String()
}

func shortLibName(fullName string) string {
	_, after, ok := strings.CutLast(fullName, "/")
	if ok {
		return after
	}
	return fullName
}
