# Lesson 8 MVCモデル
- アプリケーションの構造(アーキテクチャ)のうち、MVCモデルを例にとって学習する。

## 8-1 MVCモデルとは

アプリケーションの規模が大きくなると、1つのファイルや関数の中に「データ処理」「画面表示」「リクエスト制御」が混在し、コードの見通しが悪くなって修正や機能追加が難しくなります。これを解決するための代表的な設計パターンが **MVCモデル** です。

---

### 8-1-1 アーキテクチャとは

ソフトウェアにおける\*\*アーキテクチャ（architecture）**とは、簡単に言うと**「アプリケーション全体の構造・設計図」\*\*のことです。

建物を建てる前に「どこに柱を立て、部屋をどう配置し、配管をどう通すか」を決めるのと同じように、プログラムでも次の点をあらかじめ設計します。

* どのような役割の部品（パッケージやファイル）に分けるか
* 各部品が互いにどのようにデータをやり取りするか
* 将来の機能追加や仕様変更にどう備えるか

#### アーキテクチャを意識するメリット

* **保守性が高まる**：修正したい機能に関係する場所だけをピンポイントで探して直せる
* **開発効率が上がる**：役割ごとに分かれているため、複数人で分担して開発しやすい
* **テストしやすい**：ビジネスロジックやデータ操作を画面から切り離して単体テストできる

---

### 8-1-2 MVCモデルとは

**MVCモデル**は、アプリケーションを **Model（モデル）**・**View（ビュー）**・**Controller（コントローラー）** の3つの役割に分割して設計する、代表的なアーキテクチャパターンです。

| 役割 | 担当すること | GoのWebアプリでの例 |
| :--- | :--- | :--- |
| **M: Model（モデル）** | データ構造の定義、データベース操作、ビジネスロジック | 構造体（`User` や `Page`）、SQL実行処理、ファイル保存処理 |
| **V: View（ビュー）** | ユーザーに見せる画面の表示（HTML や JSON の出力） | `html/template` の HTML ファイル（`view.html` など） |
| **C: Controller（コントローラー）** | リクエストを受け取り、Model を呼び出し、View に結果を渡す調整役 | `http.HandleFunc` に登録するハンドラー関数 |

#### 処理の流れ（Webアプリケーションの場合）

```text
[ユーザー（ブラウザ）]
      │ ① HTTPリクエスト（例: /view/test）
      ▼
[Controller（ハンドラー）]
      │ ② データの取得・保存を依頼
      ▼
[Model（構造体・DB・ファイル）]
      │ ③ 処理結果のデータを返す
      ▼
[Controller（ハンドラー）]
      │ ④ データを渡して画面描画を依頼
      ▼
[View（HTMLテンプレート）]
      │ ⑤ HTMLレスポンスを返す
      ▼
[ユーザー（ブラウザ）]
```

#### ポイント

* **「関心事の分離」が基本**
  * View（HTML）の中に複雑なデータ計算や SQL を書かない
  * Model の中に HTTP リクエスト（`http.Request` など）の処理を持ち込まない このように各要素の責任範囲をはっきり分けることで、「デザインだけ変更する」「DBをSQLiteからPostgreSQLに変える」といった変更が、他の部分に影響を与えずに安全に行えるようになります。
* **Go言語でのフォルダ構成のイメージ**

  ```text
  myapp/
  ├── main.go
  ├── controllers/   // HTTPハンドラー（C）
  ├── models/        // 構造体・DB操作（M）
  └── views/         // HTMLテンプレート（V）
  ```

## 8-2 アプリケーション作成の準備をしよう

ここからは、MVCモデルを意識した実践的な Web API / アプリケーションを構築する準備を進めます。

本節では、以下の技術構成を前提とします。

* **API設計・自動生成**：OpenAPI（YAML）+ **`oapi-codegen`**
* **ロギング**：Go標準の **`log/slog`**（構造化ログ）
* **設定管理**：設定ファイル（`.env` 等）または環境変数
* **データベース**：**MySQL**（`database/sql` + `github.com/go-sql-driver/mysql`）

#### 想定するディレクトリ構成

```text
myapp/
├── go.mod
├── main.go
├── api/
│   ├── openapi.yaml       // OpenAPI定義ファイル
│   ├── oapi-codegen.yaml  // oapi-codegenの設定ファイル
│   └── generated.go       // 自動生成されたGoコード（直接編集しない）
├── config/
│   └── config.go          // アプリケーション設定の読み込み
├── logger/
│   └── logger.go          // ロギングの初期化設定
└── db/
    └── mysql.go           // MySQLへの接続・設定
```

---

### 8-2-1 APIのコードを自動生成しよう

**スキーマ駆動開発**（OpenAPI仕様書を先に書き、そこから Go の型やサーバーインターフェースを自動生成する方法）を使うと、設計と実装のズレを防ぎ、型安全な API を素早く作れます。

#### 1. `oapi-codegen` のインストール

```bash
go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
```

#### 2. OpenAPI定義ファイルを作成（`api/openapi.yaml`）

```yaml
openapi: "3.0.3"
info:
  title: MyApp API
  version: "1.0.0"
paths:
  /health:
    get:
      summary: ヘルスチェック
      operationId: getHealth
      responses:
        "200":
          description: OK
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/HealthResponse"
components:
  schemas:
    HealthResponse:
      type: object
      required:
        - status
      properties:
        status:
          type: string
          example: ok
```

#### 3. 生成設定ファイルを作成（`api/oapi-codegen.yaml`）

```yaml
package: api
output: generated.go
generate:
  models: true       # スキーマから構造体を生成
  std-http-server: true # 標準 net/http 用のサーバーインターフェースを生成
```

#### 4. コード生成を実行

```bash
cd api
oapi-codegen --config oapi-codegen.yaml openapi.yaml
```

これにより `api/generated.go` が作成され、`HealthResponse` 構造体や `ServerInterface` が自動生成されます。

#### ポイント

* **`go generate` を活用する**：`api/generate.go` などに `//go:generate oapi-codegen --config oapi-codegen.yaml openapi.yaml` と書いておくと、プロジェクトルートで `go generate ./...` を実行するだけで最新のコードを再生成できます。
* **`generated.go` は手で編集しない**：APIを変更したい場合は必ず `openapi.yaml` を編集して再生成します。

---

### 8-2-2 ロギングの設定を作成しよう

Go 1.21 以降で標準導入された **`log/slog`** を使うと、外部ライブラリなしでも JSON 形式などの**構造化ログ**を出力でき、運用時の検索・解析がしやすくなります。

#### `logger/logger.go`

```go
package logger

import (
	"log/slog"
	"os"
)

// Init はロガーを初期化し、デフォルトのロガーとして登録する
func Init(env string) *slog.Logger {
	var handler slog.Handler
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}

	if env == "development" {
		// 開発環境では人間が読みやすいテキスト形式・Debugレベル
		opts.Level = slog.LevelDebug
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		// 本番環境ではログ収集ツールで扱いやすい JSON 形式
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	l := slog.New(handler)
	slog.SetDefault(l)
	return l
}
```

#### 利用例

```go
slog.Info("サーバーを起動します", "port", 8080, "env", "development")
slog.Error("DB接続に失敗しました", "error", err)
```

---

### 8-2-3 アプリケーションの設定を作成しよう

ポート番号やデータベースの接続情報などは、コードに直接書く（ハードコーディングする）のではなく、**環境変数**から読み込んで構造体にまとめます。

#### `config/config.go`

```go
package config

import (
	"os"
)

// Config はアプリケーション全体の設定を保持する構造体
type Config struct {
	Env      string
	Port     string
	DBHost   string
	DBPort   string
	DBUser   string
	DBPass   string
	DBName   string
}

// Load は環境変数から設定を読み込む（未設定時はデフォルト値を使用）
func Load() *Config {
	return &Config{
		Env:    getEnv("APP_ENV", "development"),
		Port:   getEnv("APP_PORT", "8080"),
		DBHost: getEnv("DB_HOST", "127.0.0.1"),
		DBPort: getEnv("DB_PORT", "3306"),
		DBUser: getEnv("DB_USER", "root"),
		DBPass: getEnv("DB_PASS", "password"),
		DBName: getEnv("DB_NAME", "myapp"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
```

#### ポイント

* ローカル開発で `.env` ファイルを使いたい場合は、`github.com/joho/godotenv` を併用し、`config.Load()` の先頭で `godotenv.Load()` を呼び出すのが定番です。
* パスワードなどの機密情報が含まれる `.env` ファイルは、必ず `.gitignore` に追加して Git にコミットしないようにします。

---

### 8-2-4 データベースの設定をしよう

Go から **MySQL** に接続するには、標準の `database/sql` と定番ドライバ **`github.com/go-sql-driver/mysql`** を組み合わせます。

#### 1. MySQLドライバのインストール

```bash
go get github.com/go-sql-driver/mysql
```

#### 2. 接続処理の実装（`db/mysql.go`）

`mysql.Config` 構造体を使うと、文字列を手書きせずに安全な **DSN（接続文字列）** を組み立てられます。

```go
package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
	"myapp/config"
)

// OpenMySQL は MySQL への接続を確立し、*sql.DB を返す
func OpenMySQL(cfg *config.Config) (*sql.DB, error) {
	mysqlCfg := mysql.Config{
		User:                 cfg.DBUser,
		Passwd:               cfg.DBPass,
		Net:                  "tcp",
		Addr:                 fmt.Sprintf("%s:%s", cfg.DBHost, cfg.DBPort),
		DBName:               cfg.DBName,
		ParseTime:            true, // DATE/DATETIME型を Go の time.Time 型へ自動変換
		Loc:                  time.Local,
		AllowNativePasswords: true,
	}

	db, err := sql.Open("mysql", mysqlCfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("sql.Open エラー: %w", err)
	}

	// コネクションプールの設定（実務での推奨設定）
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 実際に接続できるか疎通確認する
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("db.Ping エラー: %w", err)
	}

	return db, nil
}
```

#### ポイント

* **`ParseTime: true` は必須級**：指定しないと、MySQL の `DATETIME` や `TIMESTAMP` カラムを Go の `time.Time` 型に `Scan` する際にエラーになります。
* **`db.Ping()` で早期検知**：`sql.Open` だけでは実際の接続確認が行われないため、起動時に `db.Ping()` を呼んで接続ミスやDB停止をすぐに検知します。
* **コネクションプール調整**：`SetMaxOpenConns` などで最大接続数を制御することで、高負荷時に MySQL 側の接続上限を超過するのを防げます。

## 8-3 モデルを実装しよう

ここからは、MVCモデルの **M（Model）** にあたるデータ構造とデータベース操作を実装していきます。本節では Go言語で最も定番の ORM である **GORM**（`gorm.io/gorm`）と MySQL ドライバ（`gorm.io/driver/mysql`）を使用します。（SQLite を使う場合は `gorm.io/driver/sqlite` を使用します）

#### 事前準備（パッケージのインストール）

```bash
go get -u gorm.io/gorm
go get -u gorm.io/driver/mysql
go get -u gorm.io/driver/sqlite
```

---

### 8-3-1 データベースに接続しよう

GORM を使って MySQL に接続し、`*gorm.DB` インスタンスを初期化します。内部のコネクションプール設定は、GORM から取得した `*sql.DB` に対して行います。

#### `models/db.go`

```go
package models

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"myapp/config"
)

// OpenDB は GORM 経由で MySQL に接続し、*gorm.DB を返す
func OpenDB(cfg *config.Config) (*gorm.DB, error) {
	// DSN（Data Source Name）を組み立てる
	// parseTime=True を指定して DATETIME を Go の time.Time に変換する
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPass,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	gormCfg := &gorm.Config{
		// 開発環境では発行されたSQLを確認できるように Info に設定
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err := gorm.Open(mysql.Open(dsn), gormCfg)
	if err != nil {
		return nil, fmt.Errorf("MySQL接続エラー: %w", err)
	}

	// コネクションプールの設定
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("sql.DB取得エラー: %w", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}
```

#### ポイント

* **`parseTime=True` は必須**：MySQL の `DATETIME` / `TIMESTAMP` カラムを Go の `time.Time` 型にマッピングするために必ず指定します。
* **`charset=utf8mb4`**：絵文字を含む4バイト文字を安全に扱うために指定します。

---

### 8-3-2 Categoryモデルを作成しよう

アルバムを分類するための **`Category`（カテゴリ）モデル** と、基本的な CRUD 操作（作成・一覧取得・1件取得）を実装します。

#### `models/category.go`

```go
package models

import (
	"gorm.io/gorm"
)

// Category はカテゴリ情報を表す GORM モデル
type Category struct {
	ID   uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name string `gorm:"type:varchar(100);not null;unique" json:"name"`
}

// CreateCategory は新しいカテゴリをDBに保存する
func CreateCategory(db *gorm.DB, name string) (*Category, error) {
	cat := &Category{Name: name}
	if err := db.Create(cat).Error; err != nil {
		return nil, err
	}
	return cat, nil
}

// GetCategoryByID は指定されたIDのカテゴリを1件取得する
func GetCategoryByID(db *gorm.DB, id uint) (*Category, error) {
	var cat Category
	if err := db.First(&cat, id).Error; err != nil {
		return nil, err
	}
	return &cat, nil
}

// GetAllCategories はすべてのカテゴリを取得する
func GetAllCategories(db *gorm.DB) ([]Category, error) {
	var categories []Category
	if err := db.Order("id asc").Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}
```

#### ポイント

* **GORMのタグ指定**：`gorm:"primaryKey;autoIncrement"` のようにタグを記述することで、マイグレーション時のテーブル制約を定義できます。
* **テーブル名の自動変換**：構造体名 `Category` は、GORM によって自動的に複数形・スネークケースの `categories` テーブルへマッピングされます。

---

### 8-3-3 時間に関する処理を作成しよう

作成日時（`CreatedAt`）や更新日時（`UpdatedAt`）の管理、および API（JSON）や DB とのやり取りでよく使う日付・時刻のヘルパー処理を共通化しておきます。

#### `models/time_util.go`

```go
package models

import (
	"fmt"
	"time"
)

const (
	// 日付表示・パース用の標準レイアウト
	DateLayout     = "2006-01-02"
	DateTimeLayout = "2006-01-02 15:04:05"
)

// NowUTC は現在の UTC 時刻を返す
func NowUTC() time.Time {
	return time.Now().UTC()
}

// ParseDate は "YYYY-MM-DD" 形式の文字列を time.Time 型に変換する
func ParseDate(s string) (time.Time, error) {
	t, err := time.ParseInLocation(DateLayout, s, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("日付の形式が不正です (%s): %w", s, err)
	}
	return t, nil
}

// FormatDate は time.Time 型を "YYYY-MM-DD" 形式の文字列に変換する
func FormatDate(t time.Time) string {
	return t.Format(DateLayout)
}
```

#### GORMにおける自動タイムスタンプ機能

構造体に **`CreatedAt time.Time`** と **`UpdatedAt time.Time`** を持たせる（または `gorm.Model` を埋め込む）と、GORM が `INSERT` や `UPDATE` の際に自動で現在時刻をセットしてくれます。

---

### 8-3-4 Albumモデルを作成しよう

`Category` とリレーション（関連付け）を持つ **`Album`（アルバム）モデル** を実装します。`Belongs To`（多対1）のリレーションを定義し、`Preload` でカテゴリ情報もあわせて取得できるようにします。

#### `models/album.go`

```go
package models

import (
	"time"

	"gorm.io/gorm"
)

// Album はアルバム情報を表す GORM モデル
type Album struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Title       string         `gorm:"type:varchar(255);not null" json:"title"`
	Artist      string         `gorm:"type:varchar(255);not null" json:"artist"`
	ReleaseDate time.Time      `gorm:"type:date;not null" json:"release_date"`
	CategoryID  uint           `gorm:"not null;index" json:"category_id"`
	Category    Category       `gorm:"foreignKey:CategoryID" json:"category"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"` // 論理削除用
}

// CreateAlbum は新しいアルバムをDBに保存する
func CreateAlbum(db *gorm.DB, album *Album) error {
	return db.Create(album).Error
}

// GetAlbumByID はID指定でアルバムを取得する（関連する Category も一緒に取得）
func GetAlbumByID(db *gorm.DB, id uint) (*Album, error) {
	var album Album
	// Preload("Category") で categories テーブルの情報を自動で紐付ける
	if err := db.Preload("Category").First(&album, id).Error; err != nil {
		return nil, err
	}
	return &album, nil
}

// GetAllAlbums はアルバム一覧を取得する
func GetAllAlbums(db *gorm.DB) ([]Album, error) {
	var albums []Album
	if err := db.Preload("Category").Order("release_date desc").Find(&albums).Error; err != nil {
		return nil, err
	}
	return albums, nil
}

// UpdateAlbum は既存のアルバム情報を更新する
func UpdateAlbum(db *gorm.DB, album *Album) error {
	return db.Save(album).Error
}

// DeleteAlbum はアルバムを論理削除する
func DeleteAlbum(db *gorm.DB, id uint) error {
	return db.Delete(&Album{}, id).Error
}
```

#### マイグレーションの実行例

アプリケーション起動時に `AutoMigrate` を呼び出すと、定義した構造体に合わせて MySQL 上にテーブルが自動で作成・更新されます。

```go
if err := db.AutoMigrate(&models.Category{}, &models.Album{}); err != nil {
	log.Fatalf("マイグレーションエラー: %v", err)
}
```

#### ポイント

* **`Preload("Category")` の活用**：GORM はデフォルトではリレーション先の構造体（`Category`）を自動取得しません。`Preload` を明示することで、N+1問題を防ぎつつ関連データを効率よく読み込めます。
* **論理削除（`gorm.DeletedAt`）**：`DeletedAt` フィールドを持たせるだけで、`db.Delete` が物理削除（`DELETE`）ではなく論理削除（`UPDATE ... SET deleted_at = NOW()`）として動作し、通常の `Find` / `First` では削除済みレコードが自動的に除外されます。

## 8-4 コントローラを実装しよう

ここからは、MVCモデルの **C（Controller）** にあたる HTTP リクエストの受付・レスポンス返却処理を実装します。

本節では、以下の前提に沿って **Album コントローラ** を作成します。

* `oapi-codegen` で生成されたサーバーインターフェース（`api.ServerInterface`）を満たす構造体として実装する
* `models` パッケージの関数（GORM 操作）を呼び出してデータを取得・保存する
* `log/slog` でエラーログを記録し、適切な HTTP ステータスコードと JSON を返す

---

### 8-4-1 Albumコントローラを作成しよう

コントローラには依存関係として `*gorm.DB` をフィールドに持たせ、**コンストラクタ関数（`NewAlbumController`）** 経由で注入します。

#### `controllers/album_controller.go`

```go
package controllers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"gorm.io/gorm"
	"myapp/api"
	"myapp/models"
)

// AlbumController はアルバム関連のAPIリクエストを処理するコントローラ
type AlbumController struct {
	db *gorm.DB
}

// NewAlbumController は AlbumController を生成する
func NewAlbumController(db *gorm.DB) *AlbumController {
	return &AlbumController{db: db}
}

// GetAlbums はアルバム一覧を取得して JSON で返す（GET /albums）
func (c *AlbumController) GetAlbums(w http.ResponseWriter, r *http.Request) {
	albums, err := models.GetAllAlbums(c.db)
	if err != nil {
		slog.Error("アルバム一覧の取得に失敗しました", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "アルバム一覧の取得に失敗しました",
		})
		return
	}

	writeJSON(w, http.StatusOK, albums)
}

// GetAlbumByID は指定されたIDのアルバムを1件取得する（GET /albums/{id}）
func (c *AlbumController) GetAlbumByID(w http.ResponseWriter, r *http.Request, id int64) {
	album, err := models.GetAlbumByID(c.db, uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "指定されたアルバムが見つかりません",
			})
			return
		}
		slog.Error("アルバムの取得に失敗しました", "id", id, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "アルバムの取得に失敗しました",
		})
		return
	}

	writeJSON(w, http.StatusOK, album)
}

// CreateAlbum は新しいアルバムを作成する（POST /albums）
func (c *AlbumController) CreateAlbum(w http.ResponseWriter, r *http.Request) {
	var req api.CreateAlbumRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "リクエストボディの形式が不正です",
		})
		return
	}

	// 日付文字列を time.Time に変換
	releaseDate, err := models.ParseDate(req.ReleaseDate)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	album := &models.Album{
		Title:       req.Title,
		Artist:      req.Artist,
		ReleaseDate: releaseDate,
		CategoryID:  uint(req.CategoryId),
	}

	if err := models.CreateAlbum(c.db, album); err != nil {
		slog.Error("アルバムの作成に失敗しました", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "アルバムの作成に失敗しました",
		})
		return
	}

	writeJSON(w, http.StatusCreated, album)
}

// UpdateAlbum は既存のアルバム情報を更新する（PUT /albums/{id}）
func (c *AlbumController) UpdateAlbum(w http.ResponseWriter, r *http.Request, id int64) {
	album, err := models.GetAlbumByID(c.db, uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "指定されたアルバムが見つかりません",
			})
			return
		}
		slog.Error("更新対象のアルバム取得に失敗しました", "id", id, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "アルバムの更新に失敗しました",
		})
		return
	}

	var req api.UpdateAlbumRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "リクエストボディの形式が不正です",
		})
		return
	}

	releaseDate, err := models.ParseDate(req.ReleaseDate)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	album.Title = req.Title
	album.Artist = req.Artist
	album.ReleaseDate = releaseDate
	album.CategoryID = uint(req.CategoryId)

	if err := models.UpdateAlbum(c.db, album); err != nil {
		slog.Error("アルバムの更新に失敗しました", "id", id, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "アルバムの更新に失敗しました",
		})
		return
	}

	writeJSON(w, http.StatusOK, album)
}

// DeleteAlbum は指定されたIDのアルバムを論理削除する（DELETE /albums/{id}）
func (c *AlbumController) DeleteAlbum(w http.ResponseWriter, r *http.Request, id int64) {
	if err := models.DeleteAlbum(c.db, uint(id)); err != nil {
		slog.Error("アルバムの削除に失敗しました", "id", id, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "アルバムの削除に失敗しました",
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// writeJSON は JSON レスポンスを共通形式で書き出すヘルパー関数
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("JSONレスポンスの書き込みに失敗しました", "error", err)
	}
}
```

---

#### ポイント

* **エラーの種類でステータスコードを分ける**
  * リクエストJSONのデコード失敗や日付形式エラー：`400 Bad Request`
  * GORM が `gorm.ErrRecordNotFound` を返した場合（`errors.Is` で判定）：`404 Not Found`
  * DB接続エラーなどサーバー側の予期しないエラー：`500 Internal Server Error`（詳細はログに出し、クライアントには安全なメッセージのみ返す）
* **共通ヘルパー `writeJSON` の活用**
  * `Content-Type` ヘッダーの設定や `WriteHeader` の呼び出しを共通化することで、各メソッドの見通しが良くなります。
* **インターフェースの実装確認**
  * `oapi-codegen` の `ServerInterface` とメソッドシグネチャが一致しているかをコンパイル時に保証したい場合は、`var _ api.ServerInterface = (*AlbumController)(nil)` のようなチェック行を置いておくと安心です（全エンドポイントを1つのコントローラで実装する場合）。

## 8-5 ビューを実装しよう