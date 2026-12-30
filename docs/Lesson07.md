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

## 7-3 データベースを利用しよう

## 7-4 Webアプリケーションを作成しよう