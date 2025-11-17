package index

import (
	"sort"
	"strings"

	"github.com/manattan/schemamcp/internal/schema"
)

// SearchResult は検索結果を表す
type SearchResult struct {
	Table      string                 `json:"table"`
	Column     *string                `json:"column,omitempty"`
	MatchKind  string                 `json:"match_kind"` // "table_name" | "column_name" | "comment"
	Score      float64                `json:"score"`
	Snippet    string                 `json:"snippet"`
	Source     map[string]interface{} `json:"source"`
	// 内部用
	DatabaseName string `json:"database_name"`
}

// SearchIndex は検索インデックス
type SearchIndex struct {
	schema *schema.Schema
}

// NewSearchIndex は検索インデックスを作成する
func NewSearchIndex(s *schema.Schema) *SearchIndex {
	return &SearchIndex{
		schema: s,
	}
}

// Search はキーワード検索を行う
func (idx *SearchIndex) Search(query string, kind string, limit int) []SearchResult {
	if limit <= 0 {
		limit = 20
	}

	// クエリをトークン化
	tokens := tokenize(query)
	if len(tokens) == 0 {
		return nil
	}

	var results []SearchResult

	// 全テーブルを走査
	for _, table := range idx.schema.GetAllTables() {
		// テーブル名での検索
		if kind == "any" || kind == "table" {
			if score := matchScore(tokens, table.Name); score > 0 {
				results = append(results, SearchResult{
					Table:        table.Name,
					Column:       nil,
					MatchKind:    "table_name",
					Score:        score,
					Snippet:      formatSnippet("Table: " + table.Name),
					DatabaseName: table.DatabaseName,
					Source: map[string]interface{}{
						"file": table.SourceFile,
						"line": table.LineStart,
					},
				})
			}

			// テーブルコメントでの検索
			if table.Comment != "" {
				if score := matchScore(tokens, table.Comment); score > 0 {
					results = append(results, SearchResult{
						Table:        table.Name,
						Column:       nil,
						MatchKind:    "comment",
						Score:        score * 0.9, // コメントマッチはスコアを少し下げる
						Snippet:      formatSnippet("Table " + table.Name + ": " + table.Comment),
						DatabaseName: table.DatabaseName,
						Source: map[string]interface{}{
							"file": table.SourceFile,
							"line": table.LineStart,
						},
					})
				}
			}
		}

		// カラムでの検索
		if kind == "any" || kind == "column" {
			for _, col := range table.Columns {
				// カラム名での検索
				if score := matchScore(tokens, col.Name); score > 0 {
					colName := col.Name
					results = append(results, SearchResult{
						Table:        table.Name,
						Column:       &colName,
						MatchKind:    "column_name",
						Score:        score,
						Snippet:      formatSnippet(table.Name + "." + col.Name + " " + col.Type),
						DatabaseName: table.DatabaseName,
						Source: map[string]interface{}{
							"file": table.SourceFile,
							"line": table.LineStart,
						},
					})
				}

				// カラムコメントでの検索
				if col.Comment != "" {
					if score := matchScore(tokens, col.Comment); score > 0 {
						colName := col.Name
						results = append(results, SearchResult{
							Table:        table.Name,
							Column:       &colName,
							MatchKind:    "comment",
							Score:        score * 0.85, // カラムコメントマッチはスコアをさらに下げる
							Snippet:      formatSnippet(table.Name + "." + col.Name + ": " + col.Comment),
							DatabaseName: table.DatabaseName,
							Source: map[string]interface{}{
								"file": table.SourceFile,
								"line": table.LineStart,
							},
						})
					}
				}
			}
		}
	}

	// スコアの高い順にソート
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// limit件まで返す
	if len(results) > limit {
		results = results[:limit]
	}

	return results
}

// tokenize は文字列をトークンに分割する
func tokenize(s string) []string {
	// 小文字化してスペースで分割
	s = strings.ToLower(s)
	// 複数の区切り文字で分割
	tokens := strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '_' || r == '-' || r == '.'
	})

	// 空文字を除外
	var result []string
	for _, t := range tokens {
		if t != "" {
			result = append(result, t)
		}
	}
	return result
}

// matchScore はトークンとテキストのマッチスコアを計算する
func matchScore(tokens []string, text string) float64 {
	if text == "" {
		return 0
	}

	lowerText := strings.ToLower(text)
	score := 0.0

	for _, token := range tokens {
		// 完全一致
		if lowerText == token {
			score += 2.0
		} else if strings.Contains(lowerText, token) {
			// 部分一致
			// 先頭マッチはスコアを高く
			if strings.HasPrefix(lowerText, token) {
				score += 1.5
			} else {
				score += 1.0
			}
		}
	}

	// トークン数で正規化（全トークンがマッチすることを重視）
	if len(tokens) > 0 {
		score = score / float64(len(tokens))
	}

	return score
}

// formatSnippet はスニペットをフォーマットする
func formatSnippet(text string) string {
	maxLen := 200
	if len(text) > maxLen {
		return text[:maxLen] + "..."
	}
	return text
}
