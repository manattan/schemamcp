package mcp

import (
	"context"
	"fmt"

	"github.com/manattan/schemamcp/internal/config"
	"github.com/manattan/schemamcp/internal/index"
	"github.com/manattan/schemamcp/internal/logger"
	"github.com/manattan/schemamcp/internal/parser"
	"github.com/manattan/schemamcp/internal/schema"
	"github.com/mark3labs/mcp-go/server"
)

// SchemaServer はSQL Schema MCP Server
type SchemaServer struct {
	schema      *schema.Schema
	searchIndex *index.SearchIndex
	server      *server.MCPServer
}

// NewSchemaServer はSchemaServerを作成する
func NewSchemaServer(configPath string) (*SchemaServer, error) {
	logger.Info("initializing schema server", "config", configPath)

	// 設定ファイルを読み込む
	cfg, err := config.Load(configPath)
	if err != nil {
		logger.Error("failed to load config", "error", err, "config", configPath)
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	logger.Info("config loaded", "databases", len(cfg.Databases))

	// スキーマをパースする
	s := &schema.Schema{
		Databases: make([]schema.Database, 0),
	}

	for _, dbCfg := range cfg.Databases {
		logger.Info("parsing database schema", "database", dbCfg.Name, "type", dbCfg.Type, "file", dbCfg.SchemaFile)

		db := schema.Database{
			Name:        dbCfg.Name,
			Type:        schema.DBType(dbCfg.Type),
			SchemaFile:  dbCfg.SchemaFile,
			Description: dbCfg.Description,
			Tables:      make([]schema.Table, 0),
		}

		// SQLファイルをパースする
		var tables []schema.Table
		switch db.Type {
		case schema.DBTypeMySQL:
			p := parser.NewMySQLParser()
			tables, err = p.ParseFile(dbCfg.SchemaFile, dbCfg.Name)
			if err != nil {
				logger.Error("failed to parse schema file", "error", err, "database", dbCfg.Name, "file", dbCfg.SchemaFile)
				return nil, fmt.Errorf("failed to parse schema file for %s: %w", dbCfg.Name, err)
			}
		default:
			logger.Error("unsupported database type", "type", db.Type)
			return nil, fmt.Errorf("unsupported database type: %s", db.Type)
		}

		logger.Info("schema parsed", "database", dbCfg.Name, "tables", len(tables))
		db.Tables = tables
		s.Databases = append(s.Databases, db)
	}

	// 検索インデックスを作成
	logger.Info("creating search index")
	searchIdx := index.NewSearchIndex(s)

	ss := &SchemaServer{
		schema:      s,
		searchIndex: searchIdx,
	}

	// MCPサーバーを作成
	logger.Info("creating MCP server", "name", "sql-schema-mcp", "version", "1.0.0")
	ss.server = server.NewMCPServer(
		"sql-schema-mcp",
		"1.0.0",
		server.WithResourceCapabilities(true, true),
		server.WithToolCapabilities(true),
	)

	// Resources を登録
	logger.Info("registering resources")
	ss.registerResources()
	// Tools を登録
	logger.Info("registering tools")
	ss.registerTools()

	logger.Info("schema server initialized successfully",
		"databases", len(s.Databases),
		"total_tables", len(s.GetAllTables()))

	return ss, nil
}

// Serve はMCPサーバーを起動する
func (s *SchemaServer) Serve(ctx context.Context) error {
	// Create HTTP server
	httpOpts := []server.StreamableHTTPOption{}
	httpServer := server.NewStreamableHTTPServer(s.server, httpOpts...)
	fmt.Printf("Starting HTTP server\n")

	return httpServer.Start(":8082")
}

// Shutdown はMCPサーバーをシャットダウンする
func (s *SchemaServer) Shutdown(ctx context.Context) error {
	logger.Info("shutting down MCP server")
	return nil
}
