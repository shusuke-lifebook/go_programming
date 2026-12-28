# Lesson 4 Struct オリエンテッド
- Goにはクラス継承といったオブジェクト指向プログラミングのための機能はない。
- データ型にメソッドを作成したり、構造体の中に構造体を持たせて擬似的な継承をしたりすることができる。

## 4-1 メソッドを作成しよう

Go言語にはクラス（`class`）がありませんが、\*\*特定の型（主に構造体）に紐づく関数＝「メソッド（Method）」\*\*を定義できます。データ（フィールド）と操作（メソッド）を結びつけることで、見通しの良いコードを書けます。

---

### 4-1-1 型に紐づくメソッドを作成しよう

通常の関数定義の `func` と関数名の間に **`(変数名 型)`** という記述（これを**レシーバー**と呼びます）を挟むと、その型に紐づくメソッドになります。

#### 基本構文

```go
func (レシーバー変数 レシーバー型) メソッド名(引数) 戻り値の型 {
	// 処理
}
```

#### サンプルコード

```go
package main

import "fmt"

// User 構造体の定義
type User struct {
	Name string
	Age  int
}

// User 型に紐づくメソッド Greet を定義
func (u User) Greet() {
	fmt.Printf("こんにちは、%s（%d歳）です。\n", u.Name, u.Age)
}

func main() {
	u := User{Name: "Alice", Age: 25}

	// ドット (.) を使ってメソッドを呼び出す
	u.Greet()
}
```

#### 実行結果

```text
こんにちは、Alice（25歳）です。
```

#### ポイント

* レシーバー変数名は、Goの慣習として**型の頭文字を小文字にした1〜2文字**（例：`User` なら `u`）にするのが一般的です。

---

### 4-1-2 ポインターレシーバーと値レシーバー

メソッドのレシーバーには、値をコピーして受け取る**値レシーバー `(u User)`** と、メモリアドレスを受け取る**ポインターレシーバー `(u *User)`** の2種類があります。

#### サンプルコード（違いの確認）

```go
package main

import "fmt"

type Counter struct {
	Value int
}

// 値レシーバー：コピーに対して操作するため、元の値は変わらない
func (c Counter) IncrementValue() {
	c.Value++
}

// ポインターレシーバー：元の変数そのものを書き換えられる
func (c *Counter) IncrementPointer() {
	c.Value++
}

func main() {
	c := Counter{Value: 0}

	c.IncrementValue()
	fmt.Println("値レシーバー後:", c.Value) // 0（変わらない）

	c.IncrementPointer()
	fmt.Println("ポインターレシーバー後:", c.Value) // 1（書き換わっている）
}
```

#### 実行結果

```text
値レシーバー後: 0
ポインターレシーバー後: 1
```

#### 使い分けの目安

| 種類 | 使いどころ |
| :--- | :--- |
| **ポインターレシーバー** `(u *User)` | ・メソッド内でフィールドの値を**書き換えたい**とき<br>・構造体が大きく、コピーのコストを避けたいとき |
| **値レシーバー** `(u User)` | ・値を書き換えず、**読み取り専用**の処理をするとき<br>・構造体が小さく軽量なとき |

##### ポイント

* **呼び出し時の自動変換**：`c` が通常の値であっても、Go言語が自動で `(&c).IncrementPointer()` と解釈してくれるため、呼び出し方はどちらも `c.メソッド名()` でOKです。
* **一貫性を保つ**：同じ構造体のメソッドでは、値レシーバーとポインターレシーバーを混在させず、どちらか（迷ったらポインターレシーバー）に揃えるのが実務での一般的なルールです。

---

### 4-1-3 Newで初期化時の処理を実行しよう

Go言語にはクラスのようなコンストラクタ（`constructor`）の構文はありませんが、慣習として **`New構造体名(...)`** という関数を定義して、初期化やバリデーションをまとめて行います。

#### サンプルコード

```go
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

// NewUser は User を初期化してポインタを返すコンストラクタ関数
func NewUser(name string, age int) *User {
	// 必要に応じて初期化時のチェックやデフォルト値の設定ができる
	if age < 0 {
		age = 0
	}
	return &User{
		Name: name,
		Age:  age,
	}
}

func main() {
	u1 := NewUser("Alice", 25)
	u2 := NewUser("Bob", -5) // 0歳に補正される

	fmt.Printf("u1: %+v\n", u1)
	fmt.Printf("u2: %+v\n", u2)
}
```

#### 実行結果

```text
u1: &{Name:Alice Age:25}
u2: &{Name:Bob Age:0}
```

#### ポイント

* パッケージ内に構造体が1つしかない場合は、単に `New(...)` と名付けることもあります（例：`errors.New`）。

---

### 4-1-4 構造体以外の型のメソッド

Go言語では、`type` キーワードを使って独自の型（Defined Type）を定義すれば、**`int` や `string` などの基本型をベースにした型にもメソッドを生やすことができます**。

#### サンプルコード

```go
package main

import "fmt"

// int をベースにした独自の型 MyInt を定義
type MyInt int

// MyInt 型にメソッドを追加
func (m MyInt) Double() MyInt {
	return m * 2
}

func (m MyInt) IsEven() bool {
	return m%2 == 0
}

func main() {
	n := MyInt(10)

	fmt.Println("元の値:", n)
	fmt.Println("2倍の値:", n.Double())
	fmt.Println("偶数か?:", n.IsEven())
}
```

#### 実行結果

```text
元の値: 10
2倍の値: 20
偶数か?: true
```

#### ポイント

* **制約事項**：メソッドを定義できるのは、**同じパッケージ内で定義された型のみ**です。組み込み型（`int` や `string` など）や、他のパッケージの型に直接メソッドを追加することはできません。

## 4-2 構造体の埋め込みをしよう

## 4-3 インターフェースを使ったプログラムを作ろう

## 4-4 型アサーションとswitch typeを使う

## 4-5 Stringerで表示内容を変更しよう

## 4-6 カスタムエラーを作成しよう