package logger

import "go.uber.org/zap"

// 定义一个自定义 logger，只输出 ERROR 及以上级别
type mqLogger struct {
	logger *zap.Logger
}

func (l mqLogger) Fatalf(format string, v ...interface{}) {
	l.logger.Fatal(format)
}

func (l mqLogger) Errorf(format string, v ...interface{}) {
	l.logger.Error(format)
}

func (l mqLogger) Warnf(format string, v ...interface{}) {

}

func (l mqLogger) Infof(format string, v ...interface{}) {
	// 留空：屏蔽所有 INFO 级别日志
}

func (l mqLogger) Debugf(format string, v ...interface{}) {
	// 留空：屏蔽所有 DEBUG 级别日志
}
