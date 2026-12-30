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

## 6-4 サードパーティのパッケージを利用しよう

## 6-5 ドキュメントを作成しよう

## 6-6 便利な標準パッケージを活用しよう