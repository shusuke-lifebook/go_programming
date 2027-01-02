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

## 9-3 MySQLを使ってテストを実行しよう

## 9-4 コントローラのテストを実行しよう

## 9-5 インテグレーションテストを実行しよう