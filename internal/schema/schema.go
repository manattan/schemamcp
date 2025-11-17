package schema

// DBType はデータベースの種類を表す
type DBType string

const (
	DBTypePostgreSQL DBType = "postgresql"
	DBTypeMySQL      DBType = "mysql"
)

// Column はテーブルのカラム情報を表す
type Column struct {
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Nullable bool    `json:"nullable"`
	Default  *string `json:"default,omitempty"`
	Comment  string  `json:"comment,omitempty"`
}

// Index はインデックス情報を表す
type Index struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
	Unique  bool     `json:"unique"`
}

// Table はテーブル情報を表す
type Table struct {
	Name       string   `json:"name"`
	Comment    string   `json:"comment,omitempty"`
	Columns    []Column `json:"columns"`
	PrimaryKey []string `json:"primary_key,omitempty"`
	UniqueKeys []Index  `json:"unique_keys,omitempty"`
	Indexes    []Index  `json:"indexes,omitempty"`
	// 元のファイル情報
	SourceFile string `json:"source_file"`
	LineStart  int    `json:"line_start"`
	// 複数DB対応のため、DB情報を追加
	DatabaseName string `json:"database_name"`
	DatabaseType DBType `json:"database_type"`
}

// Database はデータベース全体の情報を表す
type Database struct {
	Name        string  `json:"name"`
	Type        DBType  `json:"type"`
	SchemaFile  string  `json:"schema_file"`
	Description string  `json:"description,omitempty"`
	Tables      []Table `json:"tables"`
}

// Schema は全データベースのスキーマ情報を保持する
type Schema struct {
	Databases []Database `json:"databases"`
}

// GetAllTables は全データベースのテーブルを取得する
func (s *Schema) GetAllTables() []Table {
	var tables []Table
	for _, db := range s.Databases {
		tables = append(tables, db.Tables...)
	}
	return tables
}

// GetTable は指定されたテーブルを取得する（DB名とテーブル名で検索）
func (s *Schema) GetTable(dbName, tableName string) *Table {
	for _, db := range s.Databases {
		if db.Name != dbName {
			continue
		}
		for i := range db.Tables {
			if db.Tables[i].Name == tableName {
				return &db.Tables[i]
			}
		}
	}
	return nil
}

// FindTableByName はテーブル名のみで検索する（複数DBで同名の場合は最初にマッチしたもの）
func (s *Schema) FindTableByName(tableName string) *Table {
	for _, db := range s.Databases {
		for i := range db.Tables {
			if db.Tables[i].Name == tableName {
				return &db.Tables[i]
			}
		}
	}
	return nil
}

// GetDatabase は指定されたデータベースを取得する
func (s *Schema) GetDatabase(dbName string) *Database {
	for i := range s.Databases {
		if s.Databases[i].Name == dbName {
			return &s.Databases[i]
		}
	}
	return nil
}
