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

## 8-4 コントローラを実装しよう

## 8-5 ビューを実装しよう