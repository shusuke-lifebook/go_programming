# Lesson 6 パッケージ
- Goのコードはパッケージと言う単位で構成される。
- 自分で作成したパッケージのコードを利用したり、Goの標準パッケージやサードパーティ製のパッケージを利用することでよりさまざまなコードを書くことができる。

## 6-1 パッケージでコードを管理しよう

Go言語では、プログラムを整理・再利用するために\*\*「パッケージ（package）」\*\*という単位でコードを分割して管理します。すべてのGoファイルは、先頭で必ずいずれかのパッケージに属することを宣言します。

---

### 6-1-1 パッケージ単位でコードを分けよう

Go言語では、\*\*「1つのディレクトリ ＝ 1つのパッケージ」\*\*というルールがあります。同じディレクトリ内にあるすべての `.go` ファイルは、同じ `package` 名を持つ必要があります。

#### ディレクトリ構成の例

```text
myapp/
├── go.mod          // モジュール定義（例: module myapp）
├── main.go         // package main（実行の起点）
└── calc/
    └── math.go     // package calc（計算処理をまとめたパッケージ）
```

#### サンプルコード

**1. `go.mod`（プロジェクトの初期化時に `go mod init myapp` で作成）**

```go
module myapp

go 1.22
```

**2. `calc/math.go`（自作パッケージ側）**

```go
package calc

// Add は2つの整数を足して返す（先頭が大文字なので外部から使える）
func Add(a, b int) int {
	return a + b
}
```

**3. `main.go`（呼び出す側）**

```go
package main

import (
	"fmt"
	"myapp/calc" // "モジュール名/ディレクトリ名" でインポートする
)

func main() {
	result := calc.Add(10, 20)
	fmt.Println("合計:", result)
}
```

#### 実行結果

```text
合計: 30
```

#### ポイント

* **`package main` は特別**：実行可能なプログラム（バイナリ）を作るには、`package main` とその中の `func main()` が必要です。
* **パッケージ名は小文字の単語にする**：慣習として、パッケージ名とディレクトリ名は同じにし、小文字・単数形・アンダースコアなしの短い名前（例：`calc`, `user`, `http`）を付けます。

---

### 6-1-2 関数や型をエクスポートしよう

Go言語には、JavaやTypeScriptのような `public` / `private` といったキーワードはありません。代わりに、**識別子（関数名・型名・変数名・定数名・構造体のフィールド名）の先頭の1文字が大文字か小文字か**で、公開範囲（エクスポート）が自動的に決まります。

| 先頭の文字 | 可視性 | アクセスできる範囲 |
| :--- | :--- | :--- |
| **大文字**（例：`Add`, `User`, `Name`） | **エクスポート（公開）** | **他のパッケージ**からもアクセス可能 |
| **小文字**（例：`add`, `user`, `age`） | **非エクスポート（非公開）** | **同じパッケージ内**からのみアクセス可能 |

#### サンプルコード

**`user/user.go`**

```go
package user

import "fmt"

// User は先頭が大文字なので、他パッケージから使える
type User struct {
	Name string // 大文字：外部から読み書きできる
	age  int    // 小文字：外部から直接アクセスできない
}

// NewUser は公開コンストラクタ（age を内部で安全に設定する）
func NewUser(name string, age int) *User {
	return &User{
		Name: name,
		age:  age,
	}
}

// Greet は公開メソッド
func (u *User) Greet() {
	fmt.Printf("こんにちは、%s（%d歳）です。\n", u.Name, u.age)
}

// helper は先頭が小文字なので、user パッケージ内からしか呼べない
func helper() {
	// 内部専用の処理
}
```

**`main.go`**

```go
package main

import (
	"fmt"
	"myapp/user"
)

func main() {
	u := user.NewUser("Alice", 25)

	fmt.Println(u.Name) // OK（大文字なのでアクセス可能）
	// fmt.Println(u.age) // コンパイルエラー！（小文字なのでアクセス不可）

	u.Greet() // OK
	// user.helper()      // コンパイルエラー！（小文字なのでアクセス不可）
}
```

#### 実行結果

```text
Alice
こんにちは、Alice（25歳）です。
```

#### ポイント

* **カプセル化がシンプルに書ける** 構造体のフィールドを小文字（非公開）にしておき、公開関数 `New...` やメソッド経由でのみ操作させることで、不正な値が入れられるのを防ぐ安全な設計ができます。
* **同じパッケージ内なら別ファイルでもOK** 同じディレクトリ内の `.go` ファイル同士であれば、先頭が小文字の関数や変数であっても互いに自由に呼び出せます。


## 6-2 テストを実行しよう

Go言語には、標準ライブラリとして **`testing`** パッケージとテスト実行コマンド **`go test`** が最初から組み込まれています。外部のテストフレームワークをインストールしなくても、すぐに単体テストを書き始められます。

---

### 6-2-1 testingパッケージでテストを作ろう

Go言語でテストを書くときは、次の3つのルール（命名規則）を守ります。

| 対象 | ルール | 例 |
| :--- | :--- | :--- |
| **ファイル名** | 末尾を **`_test.go`** にする | `calc.go` → `calc_test.go` |
| **関数名** | 先頭を **`Test`** にする（後ろは大文字） | `func TestAdd(t *testing.T)` |
| **引数** | **`t *testing.T`** を受け取る | `testing.T` を使って失敗を通知する |

#### サンプルコード

**1. テスト対象：`calc.go`**

```go
package calc

// Add は2つの整数を足して返す
func Add(a, b int) int {
	return a + b
}
```

**2. テストコード：`calc_test.go`**

```go
package calc

import "testing"

func TestAdd(t *testing.T) {
	got := Add(2, 3) // 実際の結果
	want := 5        // 期待する結果

	if got != want {
		// テストを失敗として記録し、処理を継続する
		t.Errorf("Add(2, 3) = %d; 期待値 %d", got, want)
	}
}
```

#### テストの実行方法

ターミナルで対象ディレクトリ（またはプロジェクトルート）に移動し、`go test` コマンドを実行します。

```bash
# カレントディレクトリのテストを実行
go test

# 詳細な結果（各テスト関数名と実行時間）を表示
go test -v

# サブディレクトリも含めてすべてのテストを実行
go test -v ./...
```

##### 実行結果（成功時）

```text
=== RUN   TestAdd
--- PASS: TestAdd (0.00s)
PASS
ok      myapp/calc      0.002s
```

##### 実行結果（失敗時の例）

```text
=== RUN   TestAdd
    calc_test.go:10: Add(2, 3) = 6; 期待値 5
--- FAIL: TestAdd (0.00s)
FAIL
exit status 1
```

---

#### 実務でよく使う「テーブル駆動テスト」

複数の入力パターンをまとめてテストしたい場合は、スライスと `t.Run` を使った\*\*テーブル駆動テスト（Table-Driven Tests）\*\*が Go言語の定番スタイルです。

```go
package calc

import "testing"

func TestAddTable(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{name: "正の数同士", a: 2, b: 3, want: 5},
		{name: "負の数を含む", a: -1, b: 4, want: 3},
		{name: "ゼロ同士", a: 0, b: 0, want: 0},
	}

	for _, tt := range tests {
		// t.Run でテストケースごとにサブテストを作成できる
		t.Run(tt.name, func(t *testing.T) {
			got := Add(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("Add(%d, %d) = %d; 期待値 %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
```

#### ポイント

* **`t.Errorf` と `t.Fatalf` の使い分け**
  * `t.Errorf(...)`：失敗を記録したあとも、**同じテスト関数内の残りの処理を続けます**。
  * `t.Fatalf(...)`：失敗を記録し、**その時点でテスト関数を即座に中断します**（前提条件が満たせず、これ以上続けても意味がない場合に使います）。
* **`_test.go` はビルドに含まれない** `go build` で本番用のバイナリを作成するとき、`_test.go` ファイルは自動的に除外されるため、テストコードが増えてもバイナリのサイズには影響しません。


## 6-3 コードの形式を整えよう

Go言語では、インデントやスペースの入れ方などのコーディングスタイルをチームで議論しなくて済むように、**`gofmt`** という公式のコードフォーマッタが標準で用意されています。誰が書いても同じ読みやすい形式に一瞬で統一できるのが Go言語の大きな特徴です。

---

### 6-3-1 gofmtでコードの形式を整えよう

`gofmt` は、Goのソースコードを解析して公式の標準スタイルに自動で整形してくれるコマンドラインツールです。

#### よく使うオプションと実行例

| コマンド | 動作 |
| :--- | :--- |
| `gofmt main.go` | 整形した結果をターミナル（標準出力）に表示する（元ファイルは変更しない） |
| `gofmt -w main.go` | 整形した結果で**元ファイルを上書き保存**する（最もよく使う） |
| `gofmt -d main.go` | 整形前と整形後の\*\*差分（diff）\*\*だけを表示する |
| `gofmt -s -w .` | カレントディレクトリ以下の全 `.go` ファイルを、コードを簡略化（`-s`）しつつ上書き整形する |

#### サンプル（整形前と整形後）

**整形前（インデントやスペースがバラバラなコード）**

```go
package main
import "fmt"
func main(){
x:=10
y:=20
if x<y{
fmt.Println( "sum:",x+y )
}
}
```

**`gofmt -w main.go` を実行した後（整形後）**

```go
package main

import "fmt"

func main() {
	x := 10
	y := 20
	if x < y {
		fmt.Println("sum:", x+y)
	}
}
```

#### `gofmt` が自動で整えてくれる主なルール

* \*\*インデントはタブ（Tab）\*\*を使用する（スペースではない）
* 演算子（`+`, `:=`, `<` など）の前後に適切なスペースを入れる
* 関数や `if` の波括弧 `{` は同じ行の末尾に置く
* 不要な空行やカッコ内の余分なスペースを削除する

---

#### 実務での活用ポイント

* **`go fmt` コマンドとの違い** `go fmt ./...` のように `go` のサブコマンドとして実行することもできます（内部で `gofmt -l -w` を呼び出しており、パッケージ単位でまとめて整形するのに便利です）。
* **エディタの保存時自動フォーマット** VS Code（Go拡張機能）や GoLand などのエディタを使っている場合は、\*\*「ファイル保存時に自動で `gofmt`（または `goimports`）を実行する」\*\*設定にしておくのが一般的です。手動でコマンドを打つ手間がなくなり、常にきれいなコードが保たれます。
* **`goimports` も便利** 外部ツール（`golang.org/x/tools/cmd/goimports`）を入れると、`gofmt` の機能に加えて**未使用の `import` の削除や、不足している `import` の自動追加**まで行ってくれるため、実務ではよく併用されます。

## 6-4 サードパーティのパッケージを利用しよう

Go言語は標準ライブラリが非常に充実していますが、Webフレームワークやテスト用のアサーションライブラリなど、世界中の開発者が公開している**サードパーティ製パッケージ**を簡単に取り込んで利用することもできます。

---

### 6-4-1 サードパーティのパッケージのインストール

現在の Go言語では、**Go Modules（`go.mod` / `go.sum`）** という仕組みを使って外部パッケージのバージョンを管理します。

#### 1. 基本の手順

1. **モジュールを初期化する**（まだ `go.mod` がない場合のみ）

   ```bash
   go mod init myapp
   ```
2. **`go get` コマンドでパッケージをインストールする** 例として、よく使われるテスト用ライブラリ `github.com/stretchr/testify` や、UUID生成ライブラリ `github.com/google/uuid` をインストールします。

   ```bash
   go get github.com/google/uuid
   ```

   これにより、`go.mod` に依存パッケージとバージョンが追記され、`go.sum` に改ざん検証用のチェックサムが記録されます。

#### 2. サンプルコード

インストールした `github.com/google/uuid` を使って、ランダムなUUIDを生成して表示する例です。

```go
package main

import (
	"fmt"

	"github.com/google/uuid"
)

func main() {
	// サードパーティのパッケージを使って UUID (v4) を生成
	id := uuid.New()
	fmt.Println("生成されたUUID:", id.String())
}
```

#### 実行結果（例）

```text
生成されたUUID: 550e8400-e29b-41d4-a716-446655440000
```

#### 3. よく使う `go get` / `go mod` コマンド

| コマンド | 動作 |
| :--- | :--- |
| `go get パッケージ名` | 最新版のパッケージを追加する |
| `go get パッケージ名@v1.2.3` | バージョンを指定して追加・変更する |
| `go get -u パッケージ名` | パッケージを最新のマイナー/パッチバージョンへ更新する |
| `go mod tidy` | コード内で実際に使われているパッケージだけを残し、\*\*不要な依存関係を自動で削除（不足があれば追加）\*\*する |

#### ポイント

* **`go.mod` と `go.sum` は Git にコミットする** チーム開発や別の環境で同じバージョンのパッケージを再現できるように、`go.mod` と `go.sum` の両方をバージョン管理に含めるのが鉄則です。
* **インポートを書いてから `go mod tidy` でもOK** コード内に先に `import "github.com/google/uuid"` と書いてから `go mod tidy` を実行するだけでも、必要なパッケージを自動でダウンロードして `go.mod` に追加してくれます。

## 6-5 ドキュメントを作成しよう

Go言語では、**コードの直前に通常のコメント（`// ...` や `/* ... */`）を書くだけで、それがそのまま公式形式のドキュメントとして認識される**仕組みになっています。作成したコメントは、コマンドラインの `go doc` やブラウザツールの `godoc` で簡単に閲覧できます。

---

### 6-5-1 go docでコードの説明を確認しよう

`go doc` は Go本体に標準で組み込まれているコマンドです。ターミナルから標準ライブラリ、サードパーティ製パッケージ、自作コードのドキュメントや関数シグネチャをすぐに確認できます。

#### 1. ドキュメントとして認識されるコメントの書き方

パッケージ、型、関数、メソッドなどの**宣言の直前に空行を挟まずにコメントを記述**します。慣習として、先頭に対象の名前（例：`// Add は...`）を書き始めます。

```go
// Package calc は基本的な算術計算を行うためのユーティリティを提供します。
package calc

// Add は2つの整数 a と b を加算してその結果を返します。
func Add(a, b int) int {
	return a + b
}
```

#### 2. よく使う `go doc` コマンド

| コマンド | 動作 |
| :--- | :--- |
| `go doc fmt` | `fmt` パッケージの概要と公開されている型・関数の一覧を表示 |
| `go doc fmt.Println` | `fmt.Println` 関数のシグネチャと説明を表示 |
| `go doc -all fmt` | パッケージ内のすべてのドキュメントをまとめて表示 |
| `go doc -src fmt.Println` | ドキュメントに加えて**実際のソースコード**も表示 |
| `go doc ./calc` | 自作パッケージ `calc` のドキュメントを表示 |
| `go doc github.com/google/uuid` | サードパーティ製パッケージのドキュメントを表示 |

#### 実行結果（例：`go doc fmt.Println`）

```text
package fmt // import "fmt"

func Println(a ...any) (n int, err error)
    Println formats using the default formats for its operands and writes to
    standard output. Spaces are always added between operands and a newline is
    appended. It returns the number of bytes written and any write error
    encountered.
```

#### ポイント

* **最新バージョンでのAPI確認に便利** 先ほどのようにサードパーティ製パッケージの関数が見つからない・引数が分からないといった場合でも、`go doc <パッケージ名>` や `go doc <パッケージ名>.<関数名>` を叩けば、**手元の環境にインストールされている実バージョンの正確な定義**を即座に確認できます。

---

### 6-5-2 godocでブラウザ上のドキュメントを確認しよう

ターミナルではなく、Webブラウザ上で見やすいHTML形式のドキュメントを閲覧・確認したい場合は、**`godoc`** ツールを使います。

#### 1. `godoc` のインストール

`godoc` は Go本体とは別ツールとして提供されているため、`go install` でインストールします。

```bash
go install golang.org/x/tools/cmd/godoc@latest
```

※ インストール後、`godoc` コマンドが見つからない場合は、環境変数 `PATH` に `$(go env GOPATH)/bin`（Windows の場合は `%USERPROFILE%\go\bin`）が含まれているか確認してください。

#### 2. ローカルサーバーを起動してブラウザで確認する

プロジェクトのディレクトリで次のコマンドを実行します。

```bash
godoc -http=:6060
```

コマンドを実行したまま、Webブラウザで次のURLにアクセスします。

```text
http://localhost:6060/pkg/
```

標準ライブラリだけでなく、現在のプロジェクト内の自作パッケージや `go.mod` に含まれるサードパーティ製パッケージのドキュメントを、pkg.go.dev と似た見やすい画面で閲覧できます。終了したいときはターミナルで `Ctrl + C` を押します。

#### 3. 補足：`pkgsite`（新しいローカルドキュメントツール）

現在の公式ドキュメントサイト（[pkg.go.dev](https://pkg.go.dev/)）と同じデザイン・機能（Go Modules 対応）でローカル確認したい場合は、`pkgsite` を使うのもおすすめです。

```bash
# インストール
go install golang.org/x/pkgsite/cmd/pkgsite@latest

# カレントディレクトリのモジュールをブラウザ表示
pkgsite -open .
```

#### ポイント

* **コメントを書くだけで仕様書になる** 外部のドキュメント生成ツールを複雑に設定しなくても、Goの作法に沿ってコメントを書くだけで、チーム全員が `go doc` や `godoc` / `pkgsite` から最新の仕様を確認できます。
* **エディタとの連携** VS Code（Go拡張機能）や GoLand でも、関数や型にマウスカーソルを合わせる（ホバーする）と、このコメントがそのままポップアップ表示されます。

## 6-6 便利な標準パッケージを活用しよう

Go言語には、実用的な開発でよく使う機能が標準パッケージとして豊富に用意されています。ここでは代表的な **`time`** パッケージと **`regexp`** パッケージの基本的な使い方を学びます。

---

### 6-6-1 timeで時間に関するコードを書こう

日時や経過時間を扱うには、標準ライブラリの **`time`** パッケージを使用します。

#### 1. 現在時刻の取得とフォーマット（文字列変換）

Go言語の日時フォーマットは、`YYYY-MM-DD` のような記号ではなく、**`2006年1月2日 15時04分05秒`（`2006-01-02 15:04:05`）** という特定の基準日時を使ってレイアウトを指定するのが大きな特徴です。

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	// 現在時刻を取得
	now := time.Now()
	fmt.Println("現在時刻:", now)

	// 任意の形式で文字列にフォーマット
	fmt.Println("日付のみ:", now.Format("2006/01/02"))
	fmt.Println("日時:", now.Format("2006-01-02 15:04:05"))
	fmt.Println("RFC3339:", now.Format(time.RFC3339))

	// 文字列から time.Time 型へパース（変換）
	t, err := time.Parse("2006-01-02 15:04:05", "2026-12-31 23:59:59")
	if err != nil {
		fmt.Println("パースエラー:", err)
		return
	}
	fmt.Println("パース結果:", t)
}
```

#### 実行結果（例）

```text
現在時刻: 2026-12-30 18:56:00.123456 +0900 JST m=+0.001234
日付のみ: 2026/12/30
日時: 2026-12-30 18:56:00
RFC3339: 2026-12-30T18:56:00+09:00
パース結果: 2026-12-31 23:59:59 +0000 UTC
```

#### 2. 時間の加算・差分計算・スリープ

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Now()

	// 1時間30分後を計算
	after := start.Add(1*time.Hour + 30*time.Minute)
	fmt.Println("1時間30分後:", after.Format("15:04:05"))

	// 指定時間だけ処理を待機する
	time.Sleep(100 * time.Millisecond)

	// 経過時間を計測する
	elapsed := time.Since(start)
	fmt.Println("経過時間:", elapsed)
}
```

#### ポイント

* **レイアウトの覚え方**：`2006-01-02 15:04:05` は、アメリカ式の順番で **「1月2日 3時(15時)4分5秒 2006年」（1, 2, 3, 4, 5, 6）** と並んでいると覚えると忘れにくいです。
* **タイムゾーンに注意**：`time.Parse` はデフォルトで UTC として解釈します。日本時間（JST）などのローカルタイムゾーンで解釈したい場合は `time.ParseInLocation` を使いましょう。

---

### 6-6-2 regexpで正規表現のコードを書こう

文字列のパターン検索・抽出・置換を行うには、標準ライブラリの **`regexp`** パッケージを使用します。

#### 1. 基本の使い方（マッチ判定・抽出・置換）

正規表現パターンは **`regexp.MustCompile`** でコンパイルして使い回すのが基本です（パターンが不正な場合は `panic` します）。外部からの入力など失敗する可能性があるパターンには `regexp.Compile` を使い、`error` を処理します。

```go
package main

import (
	"fmt"
	"regexp"
)

func main() {
	// 郵便番号（例: 123-4567）にマッチする正規表現をコンパイル
	reZip := regexp.MustCompile(`\d{3}-\d{4}`)

	text := "住所1: 〒100-0001 東京都千代田区 / 住所2: 〒358-0000 埼玉県入間市"

	// 1. マッチするか判定する（bool）
	fmt.Println("マッチしたか:", reZip.MatchString(text))

	// 2. 最初にマッチした文字列を取得する
	fmt.Println("最初の1件:", reZip.FindString(text))

	// 3. すべてのマッチを取得する（第2引数 -1 は全件取得）
	all := reZip.FindAllString(text, -1)
	fmt.Println("全件:", all)

	// 4. マッチした部分を置換する
	masked := reZip.ReplaceAllString(text, "***-****")
	fmt.Println("置換後:", masked)
}
```

#### 実行結果

```text
マッチしたか: true
最初の1件: 100-0001
全件: [100-0001 358-0000]
置換後: 住所1: 〒***-**** 東京都千代田区 / 住所2: 〒***-**** 埼玉県入間市
```

#### 2. サブマッチ（グループ抽出）

カッコ `(...)` を使うと、マッチした文字列の一部をグループとして取り出せます。

```go
package main

import (
	"fmt"
	"regexp"
)

func main() {
	reDate := regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})`)
	matches := reDate.FindStringSubmatch("日付: 2026-12-30")

	if len(matches) == 4 {
		fmt.Println("全体:", matches[0])
		fmt.Println("年:", matches[1])
		fmt.Println("月:", matches[2])
		fmt.Println("日:", matches[3])
	}
}
```

#### 実行結果

```text
全体: 2026-12-30
年: 2026
月: 12
日: 30
```

#### ポイント

* **バッククォート（`` `...` ``）を使う**：ダブルクォート（`"..."`）では `\d` を `\\d` とエスケープする必要がありますが、バッククォートの生文字列リテラルならそのまま書けて読みやすくなります。
* **`MustCompile` はパッケージ変数に置くのがおすすめ**：同じ正規表現を関数内で毎回コンパイルするのではなく、パッケージレベル（`var reZip = regexp.MustCompile(...)`）で1度だけコンパイルしておくとパフォーマンスが向上します。