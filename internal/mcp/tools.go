package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/manattan/schemamcp/internal/logger"
	"github.com/manattan/schemamcp/internal/schema"
	mcpsdk "github.com/mark3labs/mcp-go/mcp"
)

// registerTools はMCP Toolsを登録する
func (s *SchemaServer) registerTools() {
	// list_tables
	s.server.AddTool(
		mcpsdk.Tool{
			Name:        "list_tables",
			Description: "全データベースのテーブル一覧を取得する",
			InputSchema: mcpsdk.ToolInputSchema{
				Type:       "object",
				Properties: map[string]interface{}{},
			},
		},
		s.handleListTables,
	)

	// get_table_schema
	s.server.AddTool(
		mcpsdk.Tool{
			Name:        "get_table_schema",
			Description: "特定テーブルのスキーマ情報を取得する",
			InputSchema: mcpsdk.ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"database": map[string]interface{}{
						"type":        "string",
						"description": "データベース名",
					},
					"table": map[string]interface{}{
						"type":        "string",
						"description": "テーブル名",
					},
				},
				Required: []string{"table"},
			},
		},
		s.handleGetTableSchema,
	)

	// search_schema
	s.server.AddTool(
		mcpsdk.Tool{
			Name:        "search_schema",
			Description: "テーブル名・カラム名・コメントからキーワード検索する",
			InputSchema: mcpsdk.ToolInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "検索キーワード",
					},
					"kind": map[string]interface{}{
						"type":        "string",
						"description": "検索対象 (table/column/any)",
						"enum":        []string{"table", "column", "any"},
						"default":     "any",
					},
					"limit": map[string]interface{}{
						"type":        "number",
						"description": "返す件数上限",
						"default":     20,
					},
				},
				Required: []string{"query"},
			},
		},
		s.handleSearchSchema,
	)
}

// handleListTables はlist_tablesツールのハンドラ
func (s *SchemaServer) handleListTables(ctx context.Context, request mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	start := time.Now()
	logger.Info("tool called", "tool", "list_tables")

	type TableInfo struct {
		Name         string `json:"name"`
		Comment      string `json:"comment,omitempty"`
		DatabaseName string `json:"database_name"`
		DatabaseType string `json:"database_type"`
	}

	type Response struct {
		Tables []TableInfo `json:"tables"`
	}

	var tables []TableInfo
	for _, table := range s.schema.GetAllTables() {
		tables = append(tables, TableInfo{
			Name:         table.Name,
			Comment:      table.Comment,
			DatabaseName: table.DatabaseName,
			DatabaseType: string(table.DatabaseType),
		})
	}

	resp := Response{Tables: tables}
	data, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		logger.Error("tool failed", "tool", "list_tables", "error", err, "duration_ms", time.Since(start).Milliseconds())
		return mcpsdk.NewToolResultError(fmt.Sprintf("failed to marshal response: %v", err)), nil
	}

	logger.Info("tool completed", "tool", "list_tables", "result_count", len(tables), "duration_ms", time.Since(start).Milliseconds())
	return mcpsdk.NewToolResultText(string(data)), nil
}

// handleGetTableSchema はget_table_schemaツールのハンドラ
func (s *SchemaServer) handleGetTableSchema(ctx context.Context, request mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	start := time.Now()

	// パラメータを取得
	params, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		logger.Error("tool failed", "tool", "get_table_schema", "error", "invalid arguments", "duration_ms", time.Since(start).Milliseconds())
		return mcpsdk.NewToolResultError("invalid arguments"), nil
	}

	tableName, ok := params["table"].(string)
	if !ok || tableName == "" {
		logger.Error("tool failed", "tool", "get_table_schema", "error", "table parameter is required", "duration_ms", time.Since(start).Milliseconds())
		return mcpsdk.NewToolResultError("table parameter is required"), nil
	}

	var dbName string
	if db, ok := params["database"].(string); ok {
		dbName = db
	}

	logger.Info("tool called", "tool", "get_table_schema", "table", tableName, "database", dbName)

	// database パラメータがあれば使用、なければテーブル名のみで検索
	var table *schema.Table
	if dbName != "" {
		table = s.schema.GetTable(dbName, tableName)
	} else {
		table = s.schema.FindTableByName(tableName)
	}

	if table == nil {
		logger.Error("tool failed", "tool", "get_table_schema", "error", "table not found", "table", tableName, "database", dbName, "duration_ms", time.Since(start).Milliseconds())
		return mcpsdk.NewToolResultError(fmt.Sprintf("table not found: %s", tableName)), nil
	}

	data, err := json.MarshalIndent(table, "", "  ")
	if err != nil {
		logger.Error("tool failed", "tool", "get_table_schema", "error", err, "table", tableName, "duration_ms", time.Since(start).Milliseconds())
		return mcpsdk.NewToolResultError(fmt.Sprintf("failed to marshal table: %v", err)), nil
	}

	logger.Info("tool completed", "tool", "get_table_schema", "table", tableName, "database", table.DatabaseName, "duration_ms", time.Since(start).Milliseconds())
	return mcpsdk.NewToolResultText(string(data)), nil
}

// handleSearchSchema はsearch_schemaツールのハンドラ
func (s *SchemaServer) handleSearchSchema(ctx context.Context, request mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	start := time.Now()

	// パラメータを取得
	params, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		logger.Error("tool failed", "tool", "search_schema", "error", "invalid arguments", "duration_ms", time.Since(start).Milliseconds())
		return mcpsdk.NewToolResultError("invalid arguments"), nil
	}

	query, ok := params["query"].(string)
	if !ok || query == "" {
		logger.Error("tool failed", "tool", "search_schema", "error", "query parameter is required", "duration_ms", time.Since(start).Milliseconds())
		return mcpsdk.NewToolResultError("query parameter is required"), nil
	}

	kind := "any"
	if k, ok := params["kind"].(string); ok {
		kind = k
	}

	limit := 20
	if l, ok := params["limit"].(float64); ok {
		limit = int(l)
	}

	logger.Info("tool called", "tool", "search_schema", "query", query, "kind", kind, "limit", limit)

	// 検索を実行
	results := s.searchIndex.Search(query, kind, limit)

	type Response struct {
		Results []interface{} `json:"results"`
	}

	// 検索結果を整形
	var formattedResults []interface{}
	for _, r := range results {
		formattedResults = append(formattedResults, map[string]interface{}{
			"table":         r.Table,
			"column":        r.Column,
			"match_kind":    r.MatchKind,
			"score":         r.Score,
			"snippet":       r.Snippet,
			"source":        r.Source,
			"database_name": r.DatabaseName,
		})
	}

	resp := Response{Results: formattedResults}
	data, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		logger.Error("tool failed", "tool", "search_schema", "error", err, "query", query, "duration_ms", time.Since(start).Milliseconds())
		return mcpsdk.NewToolResultError(fmt.Sprintf("failed to marshal response: %v", err)), nil
	}

	logger.Info("tool completed", "tool", "search_schema", "query", query, "result_count", len(results), "duration_ms", time.Since(start).Milliseconds())
	return mcpsdk.NewToolResultText(string(data)), nil
}
