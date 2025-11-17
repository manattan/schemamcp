package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/manattan/schemamcp/internal/logger"
	"github.com/manattan/schemamcp/internal/mcp"
)

func main() {
	// ロガーを初期化
	logger.InitDefault()

	// コマンドライン引数
	configPath := flag.String("config", "config.yaml", "Path to configuration file")
	flag.Parse()

	// MCPサーバーを作成
	server, err := mcp.NewSchemaServer(*configPath)
	if err != nil {
		logger.Error("failed to create MCP server", "error", err)
		fmt.Fprintf(os.Stderr, "Failed to create MCP server: %v\n", err)
		os.Exit(1)
	}

	// Graceful shutdown用のコンテキストとシグナルハンドリング
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// シグナルハンドリング
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// サーバー起動用のゴルーチン
	errChan := make(chan error, 1)
	go func() {
		logger.Info("starting MCP server")
		if err := server.Serve(ctx); err != nil {
			errChan <- err
		}
	}()

	// シグナルまたはエラーを待機
	select {
	case sig := <-sigChan:
		logger.Info("received signal, initiating graceful shutdown", "signal", sig.String())

		// Graceful shutdown処理
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("error during shutdown", "error", err)
		}

		// コンテキストをキャンセルして、サーバーの終了を待つ
		cancel()

		// シャットダウン完了を待つ（タイムアウト付き）
		select {
		case <-shutdownCtx.Done():
			if shutdownCtx.Err() == context.DeadlineExceeded {
				logger.Warn("shutdown timeout exceeded, forcing exit")
			}
		case <-time.After(1 * time.Second):
			logger.Info("shutdown completed successfully")
		}

	case err := <-errChan:
		logger.Error("server error", "error", err)
		fmt.Fprintf(os.Stderr, "Failed to start MCP server: %v\n", err)
		os.Exit(1)
	}
}
