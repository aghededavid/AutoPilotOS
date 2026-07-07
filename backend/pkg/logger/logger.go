package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// Logger wraps zerolog.Logger with application-specific methods.
type Logger struct {
	zl zerolog.Logger
}

// New creates a new structured logger instance.
func New(level string, env string) *Logger {
	var output io.Writer

	if env == "development" {
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
	} else {
		output = os.Stdout
	}

	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.DebugLevel
	}

	zl := zerolog.New(output).
		Level(lvl).
		With().
		Timestamp().
		Caller().
		Str("service", "autopilot").
		Logger()

	return &Logger{zl: zl}
}

// Info logs an informational message.
func (l *Logger) Info(msg string, fields ...map[string]interface{}) {
	event := l.zl.Info()
	if len(fields) > 0 {
		event = applyFields(event, fields[0])
	}
	event.Msg(msg)
}

// Error logs an error message.
func (l *Logger) Error(msg string, err error, fields ...map[string]interface{}) {
	event := l.zl.Error()
	if err != nil {
		event = event.Err(err)
	}
	if len(fields) > 0 {
		event = applyFields(event, fields[0])
	}
	event.Msg(msg)
}

// Warn logs a warning message.
func (l *Logger) Warn(msg string, fields ...map[string]interface{}) {
	event := l.zl.Warn()
	if len(fields) > 0 {
		event = applyFields(event, fields[0])
	}
	event.Msg(msg)
}

// Debug logs a debug message.
func (l *Logger) Debug(msg string, fields ...map[string]interface{}) {
	event := l.zl.Debug()
	if len(fields) > 0 {
		event = applyFields(event, fields[0])
	}
	event.Msg(msg)
}

// Fatal logs a fatal message and terminates the process.
func (l *Logger) Fatal(msg string, err error, fields ...map[string]interface{}) {
	event := l.zl.Fatal()
	if err != nil {
		event = event.Err(err)
	}
	if len(fields) > 0 {
		event = applyFields(event, fields[0])
	}
	event.Msg(msg)
}

// WithField returns a new logger with a predefined field.
func (l *Logger) WithField(key string, value interface{}) *Logger {
	return &Logger{zl: l.zl.With().Interface(key, value).Logger()}
}

// WithFields returns a new logger with predefined fields.
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	ctx := l.zl.With()
	for k, v := range fields {
		ctx = ctx.Interface(k, v)
	}
	return &Logger{zl: ctx.Logger()}
}

// Zerolog returns the underlying zerolog.Logger for advanced usage.
func (l *Logger) Zerolog() zerolog.Logger {
	return l.zl
}

func applyFields(event *zerolog.Event, fields map[string]interface{}) *zerolog.Event {
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	return event
}
