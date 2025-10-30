package http

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Logger interface {
	LogRequest(ip, method, path string, statusCode int, duration time.Duration)
	LogError(message string, err any)
	LogWarning(message string, args ...any)
	LogInfo(format string, args ...any)
	LogSuccess(format string, args ...any)
}

type ConsoleLogger struct {
	useColors bool
}

type Color string

const (
	ColorReset   Color = "\033[0m"
	ColorRed     Color = "\033[31m"
	ColorGreen   Color = "\033[32m"
	ColorYellow  Color = "\033[33m"
	ColorBlue    Color = "\033[34m"
	ColorMagenta Color = "\033[35m"
	ColorCyan    Color = "\033[36m"
	ColorWhite   Color = "\033[37m"

	ColorBrightRed    = "\033[91m"
	ColorBrightGreen  = "\033[92m"
	ColorBrightYellow = "\033[93m"
	ColorBrightBlue   = "\033[94m"
	ColorBrightCyan   = "\033[96m"

	StyleBold      = "\033[1m"
	StyleUnderline = "\033[4m"
)

func NewConsoleLogger(useColors bool) *ConsoleLogger {
	return &ConsoleLogger{useColors: useColors}
}

func (cl *ConsoleLogger) colorize(color Color, message string) string {
	if !cl.useColors {
		return message
	}
	return string(color) + message + string(ColorReset)
}

func (cl *ConsoleLogger) LogRequest(ip, method, path string, statusCode int, duration time.Duration) {
	var statusColor Color
	switch {
	case statusCode >= 200 && statusCode < 300:
		statusColor = ColorGreen // Sucesso - verde
	case statusCode >= 300 && statusCode < 400:
		statusColor = ColorBlue // Redirecionamento - azul
	case statusCode >= 400 && statusCode < 500:
		statusColor = ColorYellow // Client error - amarelo
	default:
		statusColor = ColorRed // Server error - vermelho
	}

	statusStr := cl.colorize(statusColor, fmt.Sprintf("%d", statusCode))
	methodStr := cl.colorize(ColorCyan, method)
	durationStr := cl.colorize(ColorMagenta, duration.String())

	log.Printf("%s %s %s %s %s",
		cl.colorize(ColorWhite, ip),
		methodStr,
		cl.colorize(ColorBrightCyan, path),
		statusStr,
		durationStr)
}

func (cl *ConsoleLogger) LogError(message string, err any) {
	errorMsg := fmt.Sprintf("ERROR: %s: %v", message, err)
	log.Printf("%s", cl.colorize(ColorBrightRed, errorMsg))
}

func (cl *ConsoleLogger) LogWarning(message string, args ...any) {
	fullMessage := fmt.Sprintf("WARNING: "+message, args...)
	log.Printf("%s", cl.colorize(ColorYellow, fullMessage))
}

func (cl *ConsoleLogger) LogInfo(format string, args ...any) {
	fullMessage := fmt.Sprintf("INFO: "+format, args...)
	log.Printf("%s", cl.colorize(ColorBrightBlue, fullMessage))
}

func (cl *ConsoleLogger) LogSuccess(format string, args ...any) {
	fullMessage := fmt.Sprintf("SUCCESS: "+format, args...)
	log.Printf("%s", cl.colorize(ColorGreen, fullMessage))
}

func NewConsoleLoggerAuto() *ConsoleLogger {
	useColors := os.Getenv("TERM") != "" ||
		os.Getenv("WT_SESSION") != "" || os.Getenv("ConEmuANSI") == "ON"

	return NewConsoleLogger(useColors)
}
