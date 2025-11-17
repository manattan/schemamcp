package logger

import (
	"io"
	"log/slog"
	"os"
)

var (
	// Logger はアプリケーション全体で使用するロガー
	Logger *slog.Logger
)

// Init はロガーを初期化する
func Init(output io.Writer, level slog.Level) {
	opts := &slog.HandlerOptions{
		Level: level,
	}

	handler := slog.NewJSONHandler(output, opts)
	Logger = slog.New(handler)
	slog.SetDefault(Logger)
}

// InitDefault はデフォルト設定でロガーを初期化する
func InitDefault() {
	Init(os.Stderr, slog.LevelInfo)
}

// Info はINFOレベルのログを出力する
func Info(msg string, args ...any) {
	Logger.Info(msg, args...)
}

// Error はERRORレベルのログを出力する
func Error(msg string, args ...any) {
	Logger.Error(msg, args...)
}

// Debug はDEBUGレベルのログを出力する
func Debug(msg string, args ...any) {
	Logger.Debug(msg, args...)
}

// Warn はWARNレベルのログを出力する
func Warn(msg string, args ...any) {
	Logger.Warn(msg, args...)
}
