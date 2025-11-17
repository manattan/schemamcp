package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/manattan/schemamcp/internal/logger"
	"github.com/mark3labs/mcp-go/mcp"
	mcpsdk "github.com/mark3labs/mcp-go/mcp"
)

// registerResources はMCP Resourcesを登録する
func (s *SchemaServer) registerResources() {
	// Resource一覧を返すハンドラー
	s.server.AddResource(
		mcpsdk.Resource{
			URI:         "schema://overview",
			Name:        "スキーマ全体の概要",
			Description: "全データベース・テーブルの概要",
			MIMEType:    "text/plain",
		},
		func(ctx context.Context, request mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			start := time.Now()
			logger.Info("resource requested", "uri", "schema://overview")
			result := s.getSchemaOverview()
			logger.Info("resource completed", "uri", "schema://overview", "duration_ms", time.Since(start).Milliseconds())
			return result, nil
		},
	)

	// 各テーブルの詳細リソースを動的に登録
	for _, table := range s.schema.GetAllTables() {
		// クロージャー内で使う変数をコピー
		t := table
		uri := fmt.Sprintf("schema://table/%s/%s", t.DatabaseName, t.Name)
		name := fmt.Sprintf("%s.%s", t.DatabaseName, t.Name)
		desc := t.Comment
		if desc == "" {
			desc = fmt.Sprintf("%s データベースの %s テーブル", t.DatabaseName, t.Name)
		}

		s.server.AddResource(
			mcpsdk.Resource{
				URI:         uri,
				Name:        name,
				Description: desc,
				MIMEType:    "application/json",
			},
			func(ctx context.Context, request mcpsdk.ReadResourceRequest) ([]mcp.ResourceContents, error) {
				start := time.Now()
				logger.Info("resource requested", "uri", uri, "database", t.DatabaseName, "table", t.Name)
				result, err := s.getTableDetail(t.DatabaseName, t.Name)
				if err != nil {
					logger.Error("resource failed", "uri", uri, "error", err, "duration_ms", time.Since(start).Milliseconds())
					return nil, err
				}
				logger.Info("resource completed", "uri", uri, "database", t.DatabaseName, "table", t.Name, "duration_ms", time.Since(start).Milliseconds())
				return result, nil
			},
		)
	}
}

// getSchemaOverview はスキーマ全体の概要を返す
func (s *SchemaServer) getSchemaOverview() []mcp.ResourceContents {
	var sb strings.Builder

	sb.WriteString("# SQL Schema Overview\n\n")

	for _, db := range s.schema.Databases {
		sb.WriteString(fmt.Sprintf("## Database: %s (%s)\n", db.Name, db.Type))
		if db.Description != "" {
			sb.WriteString(fmt.Sprintf("%s\n", db.Description))
		}
		sb.WriteString("\n")

		sb.WriteString("### Tables:\n")
		for _, table := range db.Tables {
			sb.WriteString(fmt.Sprintf("- **%s**", table.Name))
			if table.Comment != "" {
				sb.WriteString(fmt.Sprintf(": %s", table.Comment))
			}
			sb.WriteString(fmt.Sprintf(" (%d columns)\n", len(table.Columns)))
		}
		sb.WriteString("\n")
	}

	return []mcp.ResourceContents{
		mcp.TextResourceContents{
			MIMEType: "text/markdown",
			Text:     sb.String(),
		},
	}
}

// getTableDetail はテーブルの詳細情報を返す
func (s *SchemaServer) getTableDetail(dbName, tableName string) ([]mcp.ResourceContents, error) {
	table := s.schema.GetTable(dbName, tableName)
	if table == nil {
		return nil, fmt.Errorf("table not found: %s.%s", dbName, tableName)
	}

	// JSON形式で返す
	data, err := json.MarshalIndent(table, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal table: %w", err)
	}

	return []mcp.ResourceContents{
		mcp.TextResourceContents{
			MIMEType: "application/json",
			Text:     string(data),
		},
	}, nil
}
