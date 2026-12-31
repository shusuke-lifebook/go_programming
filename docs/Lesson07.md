# Lesson 7 Webアプリケーションの作成
- WebアプリケーションはHTTPリクエストやJSON、データベースなどと言ったさまざまな要素で構成される。
- 各要素についてそれぞれ概要を説明しつつ最後には簡単なWebアプリケーションを作成して理解を深めていきましょう

## 7-1 HTTPリクエストを送信しよう

Go言語では、標準ライブラリの **`net/http`** パッケージを使うだけで、外部ライブラリをインストールすることなく HTTP/HTTPS リクエストを送信できます。

---

### 7-1-1 GETリクエストを送信しよう

最もシンプルな GET リクエストは **`http.Get`** 関数で送信できます。レスポンスのボディ（`resp.Body`）を読み取った後は、リソースリークを防ぐために**必ず `defer resp.Body.Close()` を呼び出す**のが鉄則です。

#### サンプルコード

```go
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	// GETリクエストを送信
	resp, err := http.Get("https://httpbin.org/get")
	if err != nil {
		log.Fatalf("リクエストエラー: %v", err)
	}
	// 関数終了時に必ずレスポンスボディを閉じる
	defer resp.Body.Close()

	// レスポンスボディをすべて読み取る
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("読み取りエラー: %v", err)
	}

	fmt.Println("ステータスコード:", resp.StatusCode)
	fmt.Println("レスポンスボディ:")
	fmt.Println(string(body))
}
```

#### ポイント

* **`resp.Body.Close()` を忘れない**：閉じ忘れるとネットワーク接続が解放されず、メモリリークや接続数の枯渇につながります。
* **ステータスコードの確認**：`http.Get` は `404 Not Found` や `500 Internal Server Error` が返っても `err` にはなりません。必要に応じて `resp.StatusCode`（例：`http.StatusOK`）をチェックします。

---

### 7-1-2 http.NewRequest関数でリクエストを作成しよう

`http.Get` は手軽ですが、**HTTPヘッダー（認証トークンや `User-Agent` など）の付与**や**クエリパラメータの編集**、**タイムアウトの設定**などを行いたい場合は、**`http.NewRequest`** と **`http.Client`** を組み合わせて使います。

#### サンプルコード

```go
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

func main() {
	// 1. リクエストを作成（メソッド、URL、ボディ）
	req, err := http.NewRequest(http.MethodGet, "https://httpbin.org/get", nil)
	if err != nil {
		log.Fatalf("リクエスト作成エラー: %v", err)
	}

	// 2. カスタムヘッダーを追加
	req.Header.Set("User-Agent", "MyGoApp/1.0")
	req.Header.Set("Authorization", "Bearer my-secret-token")

	// 3. クエリパラメータを安全に追加（?name=alice&lang=go）
	q := url.Values{}
	q.Add("name", "alice")
	q.Add("lang", "go")
	req.URL.RawQuery = q.Encode()

	// 4. タイムアウトを設定した Client でリクエストを送信
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("送信エラー: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("読み取りエラー: %v", err)
	}

	fmt.Println("送信URL:", req.URL.String())
	fmt.Println("ステータス:", resp.Status)
	fmt.Println(string(body))
}
```

#### ポイント

* **実務では `http.Client{Timeout: ...}` を使う**：デフォルトの `http.Get` にはタイムアウトが設定されていないため、相手サーバーが応答しないと処理が永遠に止まる可能性があります。本番コードではタイムアウト付きの `http.Client` を使うのが基本です。
* **クエリパラメータは `url.Values` で組み立てる**：文字列結合ではなく `q.Encode()` を使うことで、日本語や記号も自動的にURLエンコードされます。

---

### 7-1-3 POSTリクエストを送信しよう

サーバーにデータを送信する POST リクエストは、手軽に送れる **`http.Post`**（または **`http.PostForm`**）を使う方法と、`http.NewRequest` を使う方法があります。Web API では JSON を送るケースが多いため、JSON を POST する例も覚えておきましょう。

#### 例1：`http.Post` で JSON データを送信する

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	// 送信するデータを JSON に変換
	user := User{Name: "Alice", Age: 25}
	jsonData, err := json.Marshal(user)
	if err != nil {
		log.Fatalf("JSONエンコードエラー: %v", err)
	}

	// POSTリクエストを送信（URL, Content-Type, ボディ）
	resp, err := http.Post(
		"https://httpbin.org/post",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		log.Fatalf("POSTエラー: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("読み取りエラー: %v", err)
	}

	fmt.Println("ステータスコード:", resp.StatusCode)
	fmt.Println(string(body))
}
```

#### 例2：`http.PostForm` でフォームデータを送信する

HTMLフォームと同じ形式（`application/x-www-form-urlencoded`）で送る場合は、`http.PostForm` が便利です。

```go
values := url.Values{
	"username": {"alice"},
	"email":    {"alice@example.com"},
}
resp, err := http.PostForm("https://httpbin.org/post", values)
```

#### ポイント

* **`bytes.NewBuffer` で `io.Reader` に変換する**：`http.Post` や `http.NewRequest` のリクエストボディは `io.Reader` 型を受け取るため、`json.Marshal` で得た `[]byte` は `bytes.NewBuffer(jsonData)`（または `bytes.NewReader(jsonData)`）でラップして渡します。
* **認証ヘッダーやタイムアウトが必要な POST**：`http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))` でリクエストを作成し、`req.Header.Set("Content-Type", "application/json")` を指定してから `client.Do(req)` で送信します。

## 7-2 JSONと構造体を相互に変換しよう

Web API との通信や設定ファイルの読み書きでは、JSON 形式のデータと Go言語の構造体を相互に変換する処理が頻繁に登場します。Go言語では標準ライブラリの **`encoding/json`** パッケージを使ってこれをシンプルに実装できます。

---

### 7-2-1 json.Unmarshal関数でJSONを構造体に変換しよう

JSON（`[]byte`）を Go の構造体へ変換（デコード）するには、**`json.Unmarshal`** 関数を使います。

#### サンプルコード

```go
package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type User struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

func main() {
	// JSONデータ（バイトスライス）
	data := []byte(`{"name":"Alice","age":25,"email":"alice@example.com"}`)

	var user User
	// 第2引数には必ず構造体のポインタ（&user）を渡す
	err := json.Unmarshal(data, &user)
	if err != nil {
		log.Fatalf("Unmarshalエラー: %v", err)
	}

	fmt.Printf("構造体: %+v\n", user)
	fmt.Println("名前:", user.Name)
}
```

#### 実行結果

```text
構造体: {Name:Alice Age:25 Email:alice@example.com}
名前: Alice
```

#### ポイント

* **フィールドは必ず大文字（エクスポート）にする**：`encoding/json` は別パッケージからリフレクションで値を書き込むため、小文字のフィールドには値が反映されません。
* **第2引数はポインタ（`&user`）**：値を書き換えてもらうため、ポインタを渡します。
* **構造体タグ（`` `json:"..."` ``）**：JSON 側のキー名（スネークケースなど）と Go 側のフィールド名（パスカルケース）を紐付けることができます。

---

### 7-2-2 json.Marshal関数で構造体をJSONに変換しよう

Go の構造体を JSON（`[]byte`）へ変換（エンコード）するには、**`json.Marshal`** 関数を使います。

#### サンプルコード

```go
package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type User struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

func main() {
	user := User{
		Name:  "Bob",
		Age:   30,
		Email: "bob@example.com",
	}

	// 構造体を JSON（[]byte）に変換
	jsonBytes, err := json.Marshal(user)
	if err != nil {
		log.Fatalf("Marshalエラー: %v", err)
	}

	fmt.Println("JSON文字列:", string(jsonBytes))

	// インデント付きで見やすく出力したい場合
	prettyJSON, _ := json.MarshalIndent(user, "", "  ")
	fmt.Println("整形済みJSON:")
	fmt.Println(string(prettyJSON))
}
```

#### 実行結果

```text
JSON文字列: {"name":"Bob","age":30,"email":"bob@example.com"}
整形済みJSON:
{
  "name": "Bob",
  "age": 30,
  "email": "bob@example.com"
}
```

---

### 7-2-3 omitemptyでデフォルト値を省略しよう

構造体タグに **`,omitempty`** を付けると、フィールドの値が\*\*ゼロ値（空文字 `""`、`0`、`false`、`nil`、空スライスなど）\*\*だったときに、JSON の出力からそのキー自体を省略できます。

#### サンプルコード

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Profile struct {
	Name     string `json:"name"`
	Nickname string `json:"nickname,omitempty"` // 空文字なら省略
	Age      int    `json:"age,omitempty"`      // 0 なら省略
	Active   bool   `json:"active,omitempty"`   // false なら省略
}

func main() {
	p := Profile{
		Name: "Charlie",
		// Nickname, Age, Active はゼロ値のまま
	}

	b, _ := json.Marshal(p)
	fmt.Println(string(b))
}
```

#### 実行結果

```text
{"name":"Charlie"}
```

#### ポイント

* フィールドを JSON から完全に除外したい場合（パスワードなど）は、`` `json:"-"` `` のようにハイフンを指定します。
* ゼロ値（例：`age: 0`）を「未設定」と区別して出力したい場合は、フィールドをポインタ型（`*int`）にします。

---

### 7-2-4 json.Marshal関数をカスタマイズしよう

型に **`MarshalJSON() ([]byte, error)`** メソッドを実装すると、`json.Marshaler` インターフェースを満たし、`json.Marshal` 時の出力形式を自由にカスタマイズできます。

#### サンプルコード（日付のフォーマットをカスタマイズする例）

```go
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// カスタム型を定義
type CustomDate struct {
	time.Time
}

// MarshalJSON を実装して "YYYY-MM-DD" 形式で出力する
func (d CustomDate) MarshalJSON() ([]byte, error) {
	formatted := fmt.Sprintf(`"%s"`, d.Format("2006-01-02"))
	return []byte(formatted), nil
}

type Event struct {
	Title string     `json:"title"`
	Date  CustomDate `json:"date"`
}

func main() {
	ev := Event{
		Title: "Go勉強会",
		Date:  CustomDate{Time: time.Date(2026, 12, 30, 18, 0, 0, 0, time.Local)},
	}

	b, _ := json.Marshal(ev)
	fmt.Println(string(b))
}
```

#### 実行結果

```text
{"title":"Go勉強会","date":"2026-12-30"}
```

---

### 7-2-5 json.Unmarshal関数をカスタマイズしよう

型に **`UnmarshalJSON(data []byte) error`** メソッド（ポインターレシーバー）を実装すると、`json.Unmarshaler` インターフェースを満たし、`json.Unmarshal` 時の変換ルールを自由にカスタマイズできます。

#### サンプルコード（"YYYY-MM-DD" 形式の文字列を `CustomDate` に変換する例）

```go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"
)

type CustomDate struct {
	time.Time
}

// UnmarshalJSON を実装（必ずポインターレシーバーにする）
func (d *CustomDate) UnmarshalJSON(data []byte) error {
	// 前後のダブルクォートを取り除く
	s := strings.Trim(string(data), `"`)
	if s == "null" || s == "" {
		return nil
	}

	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return err
	}
	d.Time = t
	return nil
}

type Event struct {
	Title string     `json:"title"`
	Date  CustomDate `json:"date"`
}

func main() {
	raw := []byte(`{"title":"Go勉強会","date":"2026-12-30"}`)

	var ev Event
	if err := json.Unmarshal(raw, &ev); err != nil {
		log.Fatalf("Unmarshalエラー: %v", err)
	}

	fmt.Printf("タイトル: %s, 日付: %s\n", ev.Title, ev.Date.Format("2006/01/02"))
}
```

#### 実行結果

```text
タイトル: Go勉強会, 日付: 2026/12/30
```

#### ポイント

* **`UnmarshalJSON` はポインターレシーバーにする**：レシーバーの値を書き換える必要があるため、`func (d *CustomDate) UnmarshalJSON(...)` とします。
* **無限再帰に注意する**：`MarshalJSON` / `UnmarshalJSON` の中で自分自身の型をそのまま `json.Marshal` / `json.Unmarshal` に渡すと無限ループになります。構造体自体をカスタマイズしたい場合は、`type Alias Event` のように\*\*型エイリアス（新しい型定義）\*\*を挟んで呼び出すのが定番テクニックです。

## 7-3 データベースを利用しよう

Go言語では、標準ライブラリの **`database/sql`** パッケージがデータベース操作のための共通インターフェースを提供しています。実際のデータベース（SQLite、MySQL、PostgreSQL など）に接続する際は、対応する**ドライバパッケージ**を組み合わせて使います。

ここでは、サーバー不要でファイル1つで手軽に扱える **SQLite** を例に学びます。

---

### 7-3-1 SQLiteを利用する準備をしよう

Go から SQLite を扱うための代表的なドライバには次の2つがあります。

| ドライバ | 特徴 |
| :--- | :--- |
| `github.com/mattn/go-sqlite3` | 最も定番。ただし C言語のライブラリを使うため **CGO（gcc等のCコンパイラ）が必要** |
| `modernc.org/sqlite` | \*\*Pure Go（CGO不要）\*\*で動作。Windows など Cコンパイラの環境構築を避けたい場合に便利 |

#### インストール手順

ここでは定番の `go-sqlite3` を例に、`go get` でドライバを追加します。

```bash
go get github.com/mattn/go-sqlite3
```

コード内では、ドライバを直接関数として呼び出すのではなく、`database/sql` に登録する目的だけで読み込むため、先頭にアンダースコア `_` を付けた**ブランクインポート**を使います。

```go
import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3" // ドライバの登録だけを行う
)
```

---

### 7-3-2 データベースを操作しよう

`database/sql` を使った基本的な操作（接続・テーブル作成・INSERT・SELECT）の流れです。

#### よく使うメソッド

* `db.Exec(query, args...)`：`CREATE TABLE` / `INSERT` / `UPDATE` / `DELETE` など、結果行を返さないSQLを実行する
* `db.Query(query, args...)`：複数行を取得する `SELECT` を実行する（`rows.Close()` が必須）
* `db.QueryRow(query, args...)`：1行だけを取得する `SELECT` を実行する

#### サンプルコード

```go
package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type User struct {
	ID   int
	Name string
	Age  int
}

func main() {
	// 1. データベースに接続（ファイルがなければ自動作成される）
	db, err := sql.Open("sqlite3", "./example.sql")
	if err != nil {
		log.Fatalf("接続エラー: %v", err)
	}
	defer db.Close()

	// 2. テーブルの作成
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		age INTEGER NOT NULL
	);`
	if _, err := db.Exec(createTableSQL); err != nil {
		log.Fatalf("テーブル作成エラー: %v", err)
	}

	// 3. データの挿入（INSERT）
	// プレースホルダ "?" を使って値を安全に渡す
	result, err := db.Exec("INSERT INTO users (name, age) VALUES (?, ?)", "Alice", 25)
	if err != nil {
		log.Fatalf("INSERTエラー: %v", err)
	}
	lastID, _ := result.LastInsertId()
	fmt.Printf("挿入されたID: %d\n", lastID)

	// 4. 複数行の取得（SELECT）
	rows, err := db.Query("SELECT id, name, age FROM users")
	if err != nil {
		log.Fatalf("SELECTエラー: %v", err)
	}
	defer rows.Close() // 必ず閉じる

	fmt.Println("--- ユーザー一覧 ---")
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Age); err != nil {
			log.Fatalf("Scanエラー: %v", err)
		}
		fmt.Printf("ID: %d, Name: %s, Age: %d\n", u.ID, u.Name, u.Age)
	}

	// 5. 1行だけ取得（QueryRow）
	var single User
	err = db.QueryRow("SELECT id, name, age FROM users WHERE id = ?", lastID).
		Scan(&single.ID, &single.Name, &single.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("該当するユーザーは見つかりませんでした")
		} else {
			log.Fatalf("QueryRowエラー: %v", err)
		}
	} else {
		fmt.Printf("1件取得: %+v\n", single)
	}
}
```

#### ポイント

* **`sql.Open` は即座に接続確認をしない**：実際に接続できるかを起動時に確認したい場合は、`db.Ping()` を呼び出します。
* **`defer rows.Close()` を忘れない**：`db.Query` の結果 `rows` を閉じ忘れると、データベース接続が解放されなくなります。

---

### 7-3-3 SQLインジェクションの例を確認しよう

**SQLインジェクション**とは、ユーザーの入力値を文字列結合でそのままSQL文に埋め込むことで、**攻撃者が意図しないSQLコマンドを実行させてしまう脆弱性**です。データの漏洩や全削除など、深刻な被害につながります。

#### 悪い例（文字列結合による脆弱なコード）

```go
// 危険！絶対にやってはいけない書き方
userInput := "' OR '1'='1"
query := fmt.Sprintf("SELECT id, name FROM users WHERE name = '%s'", userInput)

// 実際に実行されるSQL：
// SELECT id, name FROM users WHERE name = '' OR '1'='1'
rows, err := db.Query(query)
```

`'1'='1'` が常に真（true）になるため、**条件をすり抜けてテーブル内のすべてのユーザー情報が取得されてしまいます**。

#### 正しい対策（プレースホルダを使う）

SQL文の値を埋め込む箇所には **`?`**（SQLite / MySQL の場合。PostgreSQL は `$1`, `$2`...）などの**プレースホルダ**を書き、値は別の引数として渡します。

```go
// 安全！プレースホルダ（パラメータ化クエリ）を使う
userInput := "' OR '1'='1"
rows, err := db.Query("SELECT id, name FROM users WHERE name = ?", userInput)
```

これにより、データベース側が入力値を「SQLの命令」ではなく\*\*「ただの文字列データ」\*\*として厳密に扱うため、SQLインジェクションを完全に防ぐことができます。

#### ポイント

* **`fmt.Sprintf` や `+` で SQL文を組み立てない**：動的な値を条件に入れるときは、必ずプレースホルダ（`?`）を使いましょう。
* **テーブル名やカラム名はプレースホルダにできない**：もしソート順のカラム名などを動的に変えたい場合は、許可された値のリスト（ホワイトリスト）と一致するかを `switch` 文などで検証してから使用します。

## 7-4 Webアプリケーションを作成しよう

Go言語の標準ライブラリ（`os`、`net/http`、`html/template`）だけで、実用的な Web アプリケーションを外部フレームワークなしに構築できます。ここでは、Go公式チュートリアルでもおなじみの\*\*「テキストページを表示・編集・保存するシンプルなWikiアプリ」\*\*を段階的に作っていきます。

---

### 7-4-1 テキストを編集して表示するアプリケーションを作ろう

今回作成するアプリケーションの全体像と、用意するファイル構成・URL（ルーティング）は以下のとおりです。

#### 機能とルーティング

| URL | 役割 |
| :--- | :--- |
| `/view/<タイトル>` | テキストファイルを読み込んで表示する |
| `/edit/<タイトル>` | テキストを編集するフォームを表示する |
| `/save/<タイトル>` | フォームから送信された内容をファイルに保存し、`/view/<タイトル>` へリダイレクトする |

#### ディレクトリ構成

```text
gowiki/
├── main.go      // アプリケーション本体
├── view.html    // 表示用テンプレート
├── edit.html    // 編集用テンプレート
└── test.txt     // 保存されるデータファイル（自動生成）
```

---

### 7-4-2 osパッケージでテキストファイルの読み書きをしよう

まず、Wiki の1ページを表す `Page` 構造体と、ファイルを保存する `save` メソッド・ファイルを読み込む `loadPage` 関数を **`os`** パッケージで作ります。

```go
package main

import (
	"fmt"
	"os"
)

type Page struct {
	Title string
	Body  []byte
}

// ファイルに保存するメソッド（パーミッション 0600: 所有者のみ読み書き可）
func (p *Page) save() error {
	filename := p.Title + ".txt"
	return os.WriteFile(filename, p.Body, 0600)
}

// ファイルから読み込む関数
func loadPage(title string) (*Page, error) {
	filename := title + ".txt"
	body, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return &Page{Title: title, Body: body}, nil
}

func main() {
	// 動作確認：保存して読み込む
	p1 := &Page{Title: "test", Body: []byte("これはテストページです。")}
	p1.save()

	p2, _ := loadPage("test")
	fmt.Println(string(p2.Body))
}
```

#### ポイント

* **`os.WriteFile` / `os.ReadFile`**：ファイルのオープン・読み書き・クローズを1行でまとめて行ってくれる便利な関数です。

---

### 7-4-3 Webサーバーを立ち上げよう

次に、**`net/http`** パッケージを使って Web サーバーを起動し、`/view/` にアクセスされたらファイルの中身を返すようにします。

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func viewHandler(w http.ResponseWriter, r *http.Request) {
	// URL の "/view/" 以降をタイトルとして取り出す
	title := r.URL.Path[len("/view/"):]
	p, err := loadPage(title)
	if err != nil {
		http.Error(w, "ページが見つかりません", http.StatusNotFound)
		return
	}
	fmt.Fprintf(w, "<h1>%s</h1><div>%s</div>", p.Title, p.Body)
}

func main() {
	http.HandleFunc("/view/", viewHandler)
	fmt.Println("サーバーを起動します: http://localhost:8080/view/test")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

#### 動作確認

`go run main.go` を実行してブラウザで `http://localhost:8080/view/test` にアクセスすると、保存しておいた `test.txt` の内容が表示されます。

---

### 7-4-4 HTMLのテンプレートを利用しよう

Go のコードの中に HTML を直接書くのは見通しが悪いため、**`html/template`** パッケージを使って HTML を別ファイルに切り出します。`html/template` は **XSS（クロスサイトスクリプティング）対策の自動エスケープ**も行ってくれるため安全です。

#### `view.html`（表示用）

```html
<!DOCTYPE html>
<html lang="ja">
<head><meta charset="UTF-8"><title>{{.Title}}</title></head>
<body>
  <h1>{{.Title}}</h1>
  <p>[<a href="/edit/{{.Title}}">編集する</a>]</p>
  <div>{{printf "%s" .Body}}</div>
</body>
</html>
```

#### `edit.html`（編集用）

```html
<!DOCTYPE html>
<html lang="ja">
<head><meta charset="UTF-8"><title>{{.Title}} の編集</title></head>
<body>
  <h1>{{.Title}} の編集</h1>
  <form action="/save/{{.Title}}" method="POST">
    <div>
      <textarea name="body" rows="10" cols="60">{{printf "%s" .Body}}</textarea>
    </div>
    <div>
      <input type="submit" value="保存">
    </div>
  </form>
</body>
</html>
```

#### Go 側のテンプレート描画処理

```go
import "html/template"

func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
	t, err := template.ParseFiles(tmpl + ".html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = t.Execute(w, p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
```

---

### 7-4-5 Webページからの入力内容をファイルに保存しよう

編集画面（`/edit/`）と保存処理（`/save/`）のハンドラーを追加します。

* `/view/` でファイルが存在しない場合は、新規作成できるように `/edit/` へリダイレクトします。
* `/save/` では `r.FormValue("body")` でフォームの送信内容を受け取り、ファイルへ保存した後に `/view/` へリダイレクトします。

```go
func viewHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Path[len("/view/"):]
	p, err := loadPage(title)
	if err != nil {
		// ページが存在しない場合は編集画面へ誘導する
		http.Redirect(w, r, "/edit/"+title, http.StatusFound)
		return
	}
	renderTemplate(w, "view", p)
}

func editHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Path[len("/edit/"):]
	p, err := loadPage(title)
	if err != nil {
		// 新規ページの場合は空の Page 構造体を用意
		p = &Page{Title: title}
	}
	renderTemplate(w, "edit", p)
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Path[len("/save/"):]
	body := r.FormValue("body") // フォームの name="body" の値を取得
	p := &Page{Title: title, Body: []byte(body)}
	if err := p.save(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// 保存後に表示画面へリダイレクト
	http.Redirect(w, r, "/view/"+title, http.StatusFound)
}
```

---

### 7-4-6 Webアプリケーションのコードを効率化しよう

このままでも動作しますが、実用上・セキュリティ上の改善ポイントが2つあります。

1. **テンプレートを毎回読み込まない（キャッシュする）** リクエストのたびに `template.ParseFiles` でディスクから HTML を読み込むのは非効率です。**`template.Must`** を使って起動時に1度だけ読み込んで使い回します。
2. **URLのバリデーションを共通化する（クロージャの活用）** `../../etc/passwd` のような不正なファイル名を指定される（ディレクトリトラバーサル攻撃）のを防ぐため、`regexp` でURLを検証し、検証ロジックをラッパー関数（`makeHandler`）にまとめます。

#### 改善後の `main.go`（完成版）

```go
package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"regexp"
)

type Page struct {
	Title string
	Body  []byte
}

func (p *Page) save() error {
	return os.WriteFile(p.Title+".txt", p.Body, 0600)
}

func loadPage(title string) (*Page, error) {
	body, err := os.ReadFile(title + ".txt")
	if err != nil {
		return nil, err
	}
	return &Page{Title: title, Body: body}, nil
}

// 1. 起動時にテンプレートを1度だけ読み込んでキャッシュする
var templates = template.Must(template.ParseFiles("edit.html", "view.html"))

func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
	if err := templates.ExecuteTemplate(w, tmpl+".html", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// 2. 許可するURLパターン（英数字のみ）
var validPath = regexp.MustCompile("^/(edit|save|view)/([a-zA-Z0-9]+)$")

// 共通のバリデーションを行うラッパー関数（クロージャ）
func makeHandler(fn func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m := validPath.FindStringSubmatch(r.URL.Path)
		if m == nil {
			http.NotFound(w, r)
			return
		}
		fn(w, r, m[2]) // 抽出したタイトルを引数として渡す
	}
}

func viewHandler(w http.ResponseWriter, r *http.Request, title string) {
	p, err := loadPage(title)
	if err != nil {
		http.Redirect(w, r, "/edit/"+title, http.StatusFound)
		return
	}
	renderTemplate(w, "view", p)
}

func editHandler(w http.ResponseWriter, r *http.Request, title string) {
	p, err := loadPage(title)
	if err != nil {
		p = &Page{Title: title}
	}
	renderTemplate(w, "edit", p)
}

func saveHandler(w http.ResponseWriter, r *http.Request, title string) {
	body := r.FormValue("body")
	p := &Page{Title: title, Body: []byte(body)}
	if err := p.save(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/view/"+title, http.StatusFound)
}

func main() {
	http.HandleFunc("/view/", makeHandler(viewHandler))
	http.HandleFunc("/edit/", makeHandler(editHandler))
	http.HandleFunc("/save/", makeHandler(saveHandler))

	fmt.Println("サーバーを起動します: http://localhost:8080/view/test")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

#### ポイント

* **高階関数（クロージャ）で重複を排除**：各ハンドラーで繰り返していた URL 切り出し・バリデーション処理を `makeHandler` に集約することで、コードがすっきりし、検証漏れも防げます。

