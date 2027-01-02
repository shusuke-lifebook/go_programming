# Lesson 9 アプリケーションのテストを実施しよう
- モックやDockerコンテナを利用したテストについて学習する。

## 9-1 SQLiteを使ってテストを実行しよう

本番環境や開発環境で MySQL を使用している場合でも、ユニットテストのたびに MySQL サーバーを起動したり、テストデータを手動でリセットしたりするのは手間がかかります。

GORM はデータベースの方言を抽象化しているため、テスト時だけ **SQLite のインメモリデータベース（`:memory:`）** に切り替えることで、**外部サーバー不要・高速・クリーン**なユニットテストを実行できます。

#### 事前準備（テスト用ドライバのインストール）

```bash
go get -u gorm.io/driver/sqlite
```

※ Windows などで CGO（Cコンパイラ）を使わずにテストしたい場合は、Pure Go 製の `github.com/glebarez/sqlite`（`gorm.io/driver/sqlite` のドロップイン代替）を使うこともできます。

---

### 9-1-1 SQLiteを使ったモデルのユニットテスト

テストケースごとに独立したインメモリDBを作成し、`AutoMigrate` でテーブルを用意するヘルパー関数を作ると、他のテストのデータに影響されない安定したテストが書けます。

#### `models/album_test.go`

```go
package models_test

import (
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"myapp/models"
)

// setupTestDB はテスト用のインメモリ SQLite を初期化し、マイグレーション済みの *gorm.DB を返す
func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	// ":memory:" を指定すると、メモリ上に一時的な DB が作成される
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("テストDBの接続に失敗しました: %v", err)
	}

	// テスト対象のテーブルを作成
	if err := db.AutoMigrate(&models.Category{}, &models.Album{}); err != nil {
		t.Fatalf("マイグレーションに失敗しました: %v", err)
	}

	// テスト終了時に DB 接続を閉じる
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	return db
}

func TestAlbumCRUD(t *testing.T) {
	db := setupTestDB(t)

	// 1. 前提データ（Category）を作成
	cat, err := models.CreateCategory(db, "Rock")
	if err != nil {
		t.Fatalf("カテゴリ作成エラー: %v", err)
	}

	// 2. Album の作成テスト
	releaseDate := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	album := &models.Album{
		Title:       "First Album",
		Artist:      "Sample Artist",
		ReleaseDate: releaseDate,
		CategoryID:  cat.ID,
	}
	if err := models.CreateAlbum(db, album); err != nil {
		t.Fatalf("アルバム作成エラー: %v", err)
	}
	if album.ID == 0 {
		t.Fatal("作成後の album.ID が 0 のままです")
	}

	// 3. Album の1件取得テスト（Preload された Category も確認）
	got, err := models.GetAlbumByID(db, album.ID)
	if err != nil {
		t.Fatalf("アルバム取得エラー: %v", err)
	}
	if got.Title != "First Album" {
		t.Errorf("Title = %q; want %q", got.Title, "First Album")
	}
	if got.Category.Name != "Rock" {
		t.Errorf("Category.Name = %q; want %q", got.Category.Name, "Rock")
	}

	// 4. Album の更新テスト
	got.Title = "Updated Album"
	if err := models.UpdateAlbum(db, got); err != nil {
		t.Fatalf("アルバム更新エラー: %v", err)
	}
	updated, err := models.GetAlbumByID(db, album.ID)
	if err != nil {
		t.Fatalf("更新後の取得エラー: %v", err)
	}
	if updated.Title != "Updated Album" {
		t.Errorf("更新後 Title = %q; want %q", updated.Title, "Updated Album")
	}

	// 5. Album の論理削除テスト
	if err := models.DeleteAlbum(db, album.ID); err != nil {
		t.Fatalf("アルバム削除エラー: %v", err)
	}
	_, err = models.GetAlbumByID(db, album.ID)
	if err == nil {
		t.Error("削除済みのアルバムが取得できてしまいました")
	}
}
```

#### テストの実行

プロジェクトルートで次のコマンドを実行します。

```bash
go test -v ./models/...
```

#### 実行結果（例）

```text
=== RUN   TestAlbumCRUD
--- PASS: TestAlbumCRUD (0.01s)
PASS
ok      myapp/models    0.015s
```

---

#### ポイント

* **`t.Helper()` と `t.Cleanup()` を活用する**
  * `setupTestDB` に `t.Helper()` を付けておくと、失敗時にヘルパー内ではなく呼び出し元の行番号が表示されてデバッグしやすくなります。
  * `t.Cleanup()` を使えば、テスト関数の最後に `defer` を書き忘れずに DB 接続を安全に閉じられます。
* **MySQL との方言の違いに注意する**
  * SQLite は手軽にユニットテストを回すのに最適ですが、MySQL 固有の SQL 構文・制約（大文字/小文字の区別、外部キー制約のデフォルト挙動、`ENUM` 型など）は完全には一致しません。最終的な結合テストでは、Docker 等で実際の MySQL を立ち上げて確認するのがベストです。
* **`testify` を使う場合**
  * 検証箇所を簡潔にしたい場合は、`require.NoError(t, err)` や `assert.Equal(t, "First Album", got.Title)` に置き換えることで、さらに見通しの良いテストコードにできます。

## 9-2 モックを使ってテストを実行しよう

`9-1` では SQLite のインメモリデータベースを使ってテストを行いましたが、実務では次のようなケースで **SQL のモック（`DATA-DOG/go-sqlmock`）** が役立ちます。

* MySQL 固有の SQL や挙動を、実際の DB サーバーなしでテストしたい
* **DB 接続エラーやクエリ失敗といった異常系**を簡単に再現したい
* 発行される SQL クエリやバインド引数が期待通りかを厳密に検証したい

#### 事前準備（パッケージのインストール）

```bash
go get -u github.com/DATA-DOG/go-sqlmock
```

---

### 9-2-1 モックを作成しよう

`sqlmock.New()` でモック用の `*sql.DB` と `sqlmock.Sqlmock` を生成し、それを **`gorm.Open(mysql.New(...))`** に渡すことで、GORM 経由でモック DB を操作できるようになります。

#### テスト用ヘルパー関数（`setupMockDB`）

```go
package models_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// setupMockDB は go-sqlmock を組み込んだ GORM の *gorm.DB と sqlmock.Sqlmock を返す
func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	// 1. モックの *sql.DB とコントロール用の mock を作成
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmockの作成に失敗しました: %v", err)
	}

	// 2. GORM の MySQL ダイアレクトにモックの *sql.DB を渡す
	dialector := mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true, // 接続時の SELECT VERSION() をスキップ
	})

	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		t.Fatalf("GORMの初期化に失敗しました: %v", err)
	}

	// 3. テスト終了時にリソースを解放
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	return db, mock
}
```

#### ポイント

* **`SkipInitializeWithVersion: true` を指定する**：GORM は MySQL 接続時に自動で `SELECT VERSION()` を発行します。このオプションを付けておくことで、モックの期待値に余計なクエリを書く必要がなくなります。
* **GORM のトランザクションに注意**：GORM はデフォルトで `Create` / `Update` / `Delete` をトランザクション内で実行するため、モックの期待値にも `mock.ExpectBegin()` と `mock.ExpectCommit()`（異常系なら `ExpectRollback()`）を記述する必要があります。

---

### 9-2-2 モックを使ってアルバムのテストを実行しよう

ここでは `Album` モデルの **1件取得（`GetAlbumByID`）**・**新規作成（`CreateAlbum`）**・**異常系（レコード未発見）** を `go-sqlmock` でテストする例を示します。

#### `models/album_mock_test.go`

```go
package models_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/gorm"
	"myapp/models"
)

func TestGetAlbumByID_WithMock(t *testing.T) {
	db, mock := setupMockDB(t)

	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)

	// 1. albums テーブルの SELECT に対するモック応答を定義
	albumRows := sqlmock.NewRows([]string{
		"id", "title", "artist", "release_date", "category_id", "created_at", "updated_at", "deleted_at",
	}).AddRow(1, "First Album", "Sample Artist", now, 10, now, now, nil)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `albums` WHERE `albums`.`id` = ? AND `albums`.`deleted_at` IS NULL ORDER BY `albums`.`id` LIMIT ?",
	)).
		WithArgs(uint(1), 1).
		WillReturnRows(albumRows)

	// 2. Preload("Category") により発行される categories テーブルの SELECT を定義
	categoryRows := sqlmock.NewRows([]string{"id", "name"}).
		AddRow(10, "Rock")

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `categories` WHERE `categories`.`id` = ?",
	)).
		WithArgs(uint(10)).
		WillReturnRows(categoryRows)

	// 3. テスト対象の関数を実行
	got, err := models.GetAlbumByID(db, 1)
	if err != nil {
		t.Fatalf("GetAlbumByID エラー: %v", err)
	}

	// 4. 結果の検証
	if got.Title != "First Album" {
		t.Errorf("Title = %q; want %q", got.Title, "First Album")
	}
	if got.Category.Name != "Rock" {
		t.Errorf("Category.Name = %q; want %q", got.Category.Name, "Rock")
	}

	// 5. 定義したモックのクエリがすべて期待通りに呼ばれたか検証
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("未実行の期待クエリがあります: %v", err)
	}
}

func TestGetAlbumByID_NotFound_WithMock(t *testing.T) {
	db, mock := setupMockDB(t)

	// レコードが見つからないエラーをシミュレート
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `albums`",
	)).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := models.GetAlbumByID(db, 999)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("err = %v; want %v", err, gorm.ErrRecordNotFound)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("未実行の期待クエリがあります: %v", err)
	}
}

func TestCreateAlbum_WithMock(t *testing.T) {
	db, mock := setupMockDB(t)

	releaseDate := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	album := &models.Album{
		Title:       "New Album",
		Artist:      "New Artist",
		ReleaseDate: releaseDate,
		CategoryID:  10,
	}

	// GORM の Create は内部でトランザクションを開始するため Begin -> Exec -> Commit を定義
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `albums`")).
		WillReturnResult(sqlmock.NewResult(42, 1)) // LastInsertID=42, RowsAffected=1
	mock.ExpectCommit()

	if err := models.CreateAlbum(db, album); err != nil {
		t.Fatalf("CreateAlbum エラー: %v", err)
	}
	if album.ID != 42 {
		t.Errorf("album.ID = %d; want %d", album.ID, 42)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("未実行の期待クエリがあります: %v", err)
	}
}
```

#### テストの実行

```bash
go test -v ./models/...
```

#### 実行結果（例）

```text
=== RUN   TestGetAlbumByID_WithMock
--- PASS: TestGetAlbumByID_WithMock (0.00s)
=== RUN   TestGetAlbumByID_NotFound_WithMock
--- PASS: TestGetAlbumByID_NotFound_WithMock (0.00s)
=== RUN   TestCreateAlbum_WithMock
--- PASS: TestCreateAlbum_WithMock (0.00s)
PASS
ok      myapp/models    0.012s
```

---

#### ポイント

* **`regexp.QuoteMeta` を使う**：`go-sqlmock` はデフォルトで期待クエリを正規表現として評価します。SQL に含まれる `*` や `?` をそのまま文字として一致させたい場合は、`regexp.QuoteMeta(...)` でエスケープするのが定石です。
* **`mock.ExpectationsWereMet()` を忘れない**：これを最後に呼び出すことで、「定義したのに実行されなかったクエリ」や「順序違い」を確実に検知できます。
* **SQLite テストとの使い分け**：
  * **SQLite（`9-1`）**：実際に SQL を実行してデータの整合性・リレーション・論理削除の挙動をまとめて確認したいときに便利。
  * **go-sqlmock（`9-2`）**：DB 障害や `ErrRecordNotFound` などの異常系を再現したいときや、発行される SQL 自体を厳密に確認したいときに便利。

## 9-3 MySQLを使ってテストを実行しよう

## 9-4 コントローラのテストを実行しよう

## 9-5 インテグレーションテストを実行しよう