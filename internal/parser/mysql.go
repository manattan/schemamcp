package parser

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/manattan/schemamcp/internal/schema"
)

// MySQLParser はMySQL用のSQLパーサー
type MySQLParser struct{}

// NewMySQLParser はMySQLParserを作成する
func NewMySQLParser() *MySQLParser {
	return &MySQLParser{}
}

// ParseFile はSQLファイルをパースしてテーブル情報を抽出する
func (p *MySQLParser) ParseFile(filepath string, dbName string) ([]schema.Table, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return p.Parse(string(content), filepath, dbName)
}

// Parse はSQL文字列をパースしてテーブル情報を抽出する
func (p *MySQLParser) Parse(sqlContent, filename, dbName string) ([]schema.Table, error) {
	var tables []schema.Table

	// CREATE TABLE文を抽出（(?s)は改行にもマッチするDOTALLモード）
	// 閉じカッコの後に ENGINE, CHARSET などのテーブルオプションがあることを考慮
	createTableRegex := regexp.MustCompile(`(?is)CREATE\s+TABLE\s+` + "`?" + `([a-zA-Z0-9_]+)` + "`?" + `\s*\((.*?)\)([^;]*);`)
	matches := createTableRegex.FindAllStringSubmatch(sqlContent, -1)

	for _, match := range matches {
		tableName := match[1]
		tableBody := match[2]
		tableOptions := ""
		if len(match) > 3 {
			tableOptions = match[3]
		}

		// テーブルコメントを抽出（テーブルオプション部分から）
		tableComment := ""
		commentRegex := regexp.MustCompile(`(?i)COMMENT\s*=\s*['"](.+?)['"]`)
		if commentMatch := commentRegex.FindStringSubmatch(tableOptions); commentMatch != nil {
			tableComment = commentMatch[1]
		}

		// テーブルの行番号を取得
		lineStart := countLines(sqlContent, strings.Index(sqlContent, match[0]))

		table := schema.Table{
			Name:         tableName,
			Comment:      tableComment,
			DatabaseName: dbName,
			DatabaseType: schema.DBTypeMySQL,
			SourceFile:   filename,
			LineStart:    lineStart,
		}

		// カラム定義、制約を解析
		lines := strings.Split(tableBody, ",")
		var columnLines []string
		var constraintLines []string

		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}

			// 制約かカラムかを判定
			if isConstraintLine(trimmed) {
				constraintLines = append(constraintLines, trimmed)
			} else {
				columnLines = append(columnLines, trimmed)
			}
		}

		// カラムを解析
		for _, line := range columnLines {
			if col := parseColumn(line); col != nil {
				table.Columns = append(table.Columns, *col)
			}
		}

		// 制約を解析
		for _, line := range constraintLines {
			parseConstraint(line, &table)
		}

		tables = append(tables, table)
	}

	return tables, nil
}

// isConstraintLine は行が制約定義かどうかを判定する
func isConstraintLine(line string) bool {
	upper := strings.ToUpper(line)
	return strings.HasPrefix(upper, "PRIMARY KEY") ||
		strings.HasPrefix(upper, "UNIQUE KEY") ||
		strings.HasPrefix(upper, "UNIQUE INDEX") ||
		strings.HasPrefix(upper, "KEY") ||
		strings.HasPrefix(upper, "INDEX") ||
		strings.HasPrefix(upper, "CONSTRAINT") ||
		strings.HasPrefix(upper, "FOREIGN KEY")
}

// parseColumn はカラム定義を解析する
func parseColumn(line string) *schema.Column {
	// カラム名を抽出（バッククォートで囲まれている場合も対応）
	colNameRegex := regexp.MustCompile(`^` + "`?" + `([a-zA-Z0-9_]+)` + "`?" + `\s+`)
	nameMatch := colNameRegex.FindStringSubmatch(line)
	if nameMatch == nil {
		return nil
	}
	colName := nameMatch[1]

	// 残りの部分を取得
	rest := strings.TrimSpace(line[len(nameMatch[0]):])

	// データ型を抽出（括弧内のサイズも含む）
	typeRegex := regexp.MustCompile(`^([A-Z]+(?:\([^)]+\))?)`)
	typeMatch := typeRegex.FindStringSubmatch(strings.ToUpper(rest))
	if typeMatch == nil {
		return nil
	}
	colType := typeMatch[1]

	// NULL制約
	nullable := !strings.Contains(strings.ToUpper(rest), "NOT NULL")

	// デフォルト値を抽出
	var defaultValue *string
	defaultRegex := regexp.MustCompile(`(?i)DEFAULT\s+([^,\s]+|'[^']*')`)
	if defaultMatch := defaultRegex.FindStringSubmatch(rest); defaultMatch != nil {
		val := strings.Trim(defaultMatch[1], "'")
		defaultValue = &val
	}

	// コメントを抽出
	comment := ""
	commentRegex := regexp.MustCompile(`(?i)COMMENT\s+['"](.*?)['"]`)
	if commentMatch := commentRegex.FindStringSubmatch(rest); commentMatch != nil {
		comment = commentMatch[1]
	}

	return &schema.Column{
		Name:     colName,
		Type:     colType,
		Nullable: nullable,
		Default:  defaultValue,
		Comment:  comment,
	}
}

// parseConstraint は制約定義を解析する
func parseConstraint(line string, table *schema.Table) {
	upper := strings.ToUpper(line)

	// PRIMARY KEY
	if strings.HasPrefix(upper, "PRIMARY KEY") {
		cols := extractColumns(line)
		table.PrimaryKey = cols
		return
	}

	// UNIQUE KEY / UNIQUE INDEX
	if strings.HasPrefix(upper, "UNIQUE KEY") || strings.HasPrefix(upper, "UNIQUE INDEX") {
		name, cols := extractIndexInfo(line)
		table.UniqueKeys = append(table.UniqueKeys, schema.Index{
			Name:    name,
			Columns: cols,
			Unique:  true,
		})
		return
	}

	// KEY / INDEX
	if strings.HasPrefix(upper, "KEY") || strings.HasPrefix(upper, "INDEX") {
		name, cols := extractIndexInfo(line)
		table.Indexes = append(table.Indexes, schema.Index{
			Name:    name,
			Columns: cols,
			Unique:  false,
		})
		return
	}
}

// extractColumns はカラムリストを抽出する
func extractColumns(line string) []string {
	// カッコ内のカラムリストを抽出
	colRegex := regexp.MustCompile(`\((.*?)\)`)
	match := colRegex.FindStringSubmatch(line)
	if match == nil {
		return nil
	}

	colStr := match[1]
	var columns []string
	for _, col := range strings.Split(colStr, ",") {
		trimmed := strings.TrimSpace(col)
		// バッククォートを削除
		trimmed = strings.Trim(trimmed, "`")
		if trimmed != "" {
			columns = append(columns, trimmed)
		}
	}
	return columns
}

// extractIndexInfo はインデックス名とカラムリストを抽出する
func extractIndexInfo(line string) (string, []string) {
	// インデックス名とカラムリストを抽出
	// 形式: [UNIQUE] KEY index_name (col1, col2, ...)
	indexRegex := regexp.MustCompile(`(?i)(?:UNIQUE\s+)?(?:KEY|INDEX)\s+` + "`?" + `([a-zA-Z0-9_]+)` + "`?" + `\s*\((.*?)\)`)
	match := indexRegex.FindStringSubmatch(line)
	if match == nil {
		return "", nil
	}

	name := match[1]
	colStr := match[2]
	var columns []string
	for _, col := range strings.Split(colStr, ",") {
		trimmed := strings.TrimSpace(col)
		// バッククォートを削除
		trimmed = strings.Trim(trimmed, "`")
		if trimmed != "" {
			columns = append(columns, trimmed)
		}
	}
	return name, columns
}

// countLines は指定された位置までの行数を数える
func countLines(content string, pos int) int {
	if pos < 0 || pos > len(content) {
		return 0
	}
	return strings.Count(content[:pos], "\n") + 1
}
