package main

/*
#cgo LDFLAGS: -llog
#include <android/log.h>
#include <stdlib.h>
static void writeLog(const char *record) {
 __android_log_write(ANDROID_LOG_INFO, "EndlessNet", record);
}
*/
import "C"

import (
	"log/slog"
	"unsafe"

	"github.com/endless-net/client/internal/app"
)

type androidLogWriter struct{}

func (androidLogWriter) Write(data []byte) (int, error) {
	record := C.CString(string(data))
	defer C.free(unsafe.Pointer(record))
	C.writeLog(record)
	return len(data), nil
}

var runtimeLog = slog.New(slog.NewJSONHandler(androidLogWriter{}, nil))

func logStep(operation string, err error) {
	app.LogAndroidStep(runtimeLog, operation, err)
}
