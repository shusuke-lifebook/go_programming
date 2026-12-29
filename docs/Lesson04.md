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

Go言語にはクラス継承（`extends`）の仕組みがありませんが、\*\*「構造体の埋め込み（Embedding）」\*\*を使うことで、別の構造体が持つフィールドやメソッドをそのまま再利用し、機能を引き継いだような振る舞いを実現できます。

---

### 4-2-1 構造体の中に構造体を埋め込もう

構造体の定義の中に、**フィールド名を付けずに型名だけ**を書くと、その構造体が埋め込まれます（匿名フィールド）。

埋め込まれた構造体のフィールドやメソッドには、**外側の構造体から直接ドット `.` でアクセス**できます。

#### サンプルコード

```go
package main

import "fmt"

// ベースとなる構造体
type User struct {
	Name string
	Age  int
}

// User に紐づくメソッド
func (u User) Greet() {
	fmt.Printf("こんにちは、%s（%d歳）です。\n", u.Name, u.Age)
}

// User を埋め込んだ Admin 構造体
type Admin struct {
	User        // フィールド名を書かずに型名だけを書く（埋め込み）
	Role string // Admin 独自のフィールド
}

func main() {
	// 初期化するときは、埋め込んだ型名 (User) を指定する
	admin := Admin{
		User: User{
			Name: "Alice",
			Age:  30,
		},
		Role: "SuperAdmin",
	}

	// admin.User.Name ではなく、直接 admin.Name でアクセスできる
	fmt.Println("名前:", admin.Name)
	fmt.Println("権限:", admin.Role)

	// 埋め込まれた User のメソッドも直接呼び出せる
	admin.Greet()
}
```

#### 実行結果

```text
名前: Alice
権限: SuperAdmin
こんにちは、Alice（30歳）です。
```

---

#### メソッドの上書き（シャドーイング）

外側の構造体に**同じ名前のメソッド**を定義すると、外側のメソッドが優先して呼び出されます。埋め込んだ側のメソッドを明示的に呼びたい場合は、`admin.User.Greet()` のように型名を経由します。

```go
package main

import "fmt"

type User struct {
	Name string
}

func (u User) Greet() {
	fmt.Printf("一般ユーザー: %s です。\n", u.Name)
}

type Admin struct {
	User
}

// Admin 側で同じ名前の Greet メソッドを定義
func (a Admin) Greet() {
	fmt.Printf("管理者: %s です。\n", a.Name)
}

func main() {
	admin := Admin{User: User{Name: "Alice"}}

	admin.Greet()      // Admin の Greet が呼ばれる
	admin.User.Greet() // 埋め込んだ User の Greet を明示的に呼ぶ
}
```

##### 実行結果

```text
管理者: Alice です。
一般ユーザー: Alice です。
```

---

#### ポイント

* **「継承」ではなく「コンポジション（合成）」** `Admin` は `User` のサブクラスではなく、「`Admin` が `User` を持っている（has-a）」という関係です。そのため、`func f(u User)` のような引数に `Admin` をそのまま渡すことはできません（`admin.User` を渡す必要があります）。
* **ポインタを埋め込むことも可能** `type Admin struct { *User }` のようにポインタで埋め込むこともできますが、初期化時に `User` を設定し忘れると `nil` ポインタ参照で `panic` になるため注意が必要です。
* **インターフェースとも相性が良い** 埋め込んだ構造体が特定のインターフェースを満たしていれば、外側の構造体も自動的にそのインターフェースを満たすことになります。

## 4-3 インターフェースを使ったプログラムを作ろう

インターフェース（`interface`）は、**「この型はどのようなメソッドを持っているべきか」という振る舞いのルール（設計図）を定義するための仕組み**です。異なる構造体であっても、同じインターフェースを満たしていれば同じように扱うことができます。

---

### 4-3-1 インターフェースを作成しよう

`type インターフェース名 interface { メソッド名(引数) 戻り値 }` という構文で定義します。メソッドの中身（実装）は書かず、**名前・引数・戻り値の型（シグネチャ）のみ**を定義します。

#### サンプルコード

```go
package main

import "fmt"

// Speaker インターフェースの定義
// Speak() string メソッドを持つ型はすべて Speaker として扱える
type Speaker interface {
	Speak() string
}

// Dog 構造体
type Dog struct {
	Name string
}

func (d Dog) Speak() string {
	return d.Name + ": ワン！"
}

// Cat 構造体
type Cat struct {
	Name string
}

func (c Cat) Speak() string {
	return c.Name + ": ニャー！"
}

// インターフェースを引数に取る関数
func makeItSpeak(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	dog := Dog{Name: "ポチ"}
	cat := Cat{Name: "タマ"}

	// 異なる型でも、同じ Speaker として関数に渡せる
	makeItSpeak(dog)
	makeItSpeak(cat)
}
```

#### 実行結果

```text
ポチ: ワン！
タマ: ニャー！
```

#### ポイント

* **命名の慣習**：メソッドが1つだけのインターフェースには、動詞に **`-er`** を付けるのが Go言語の一般的な慣習です（例：`Reader`, `Writer`, `Speaker`）。
* **空のインターフェース（`any` / `interface{}`）**：メソッドを1つも定義しないインターフェースは、あらゆる型の値を代入できます。Go 1.18 以降は `interface{}` の別名として **`any`** が用意されています。

---

### 4-3-2 ダックタイピング

> 「アヒルのように歩き、アヒルのように鳴くのなら、それはアヒルだ」

JavaやC#などの言語では `class Dog implements Speaker` のように「どのインターフェースを実装するか」を明示的に宣言する必要があります。

一方、Go言語は\*\*暗黙的な実装（構造的型付け／ダックタイピング的アプローチ）\*\*を採用しています。**インターフェースが要求するメソッドをすべて持っていれば、宣言なしに自動でそのインターフェースを満たしているとみなされます。**

#### サンプルコード

```go
package main

import "fmt"

// 支払い方法を表すインターフェース
type Payment interface {
	Pay(amount int)
}

// クレジットカード（Payment を実装すると宣言していない）
type CreditCard struct{}

func (c CreditCard) Pay(amount int) {
	fmt.Printf("クレジットカードで %d 円支払いました\n", amount)
}

// 電子マネー（Payment を実装すると宣言していない）
type EMoney struct{}

func (e EMoney) Pay(amount int) {
	fmt.Printf("電子マネーで %d 円支払いました\n", amount)
}

// インターフェースを受け取る処理
func checkout(p Payment, amount int) {
	p.Pay(amount)
}

func main() {
	// どちらも Pay(int) メソッドを持っているため、Payment として扱える
	payments := []Payment{
		CreditCard{},
		EMoney{},
	}

	for _, p := range payments {
		checkout(p, 1500)
	}
}
```

#### 実行結果

```text
クレジットカードで 1500 円支払いました
電子マネーで 1500 円支払いました
```

#### ポイント

* **柔軟な設計とテストのしやすさ**：後からインターフェースを定義しても、既存の構造体（外部パッケージの型であっても）を書き換えることなくインターフェースを適用できます。また、テスト時にモック（偽物の構造体）に差し替えやすくなるという大きなメリットがあります。
* **コンパイル時の型チェック**：Goのダックタイピングは実行時ではなく**コンパイル時**にチェックされます。必要なメソッドが足りなかったり、引数の型が違ったりする場合はコンパイルエラーになるため安全です。

## 4-4 型アサーションとswitch typeを使う

インターフェース型（特に空のインターフェース `any` / `interface{}`）の変数にはさまざまな型の値を格納できますが、**中身を具体的な型として取り出して操作したい場合**に、「型アサーション」や「`switch type`（型スイッチ）」を使用します。

---

### 4-4-1 型アサーションについて学ぼう

型アサーションは、インターフェース型の値に対して **`変数.(具体的な型)`** と記述し、中身の値を指定した型として取り出す仕組みです。

#### 1. 基本の書き方（失敗すると panic する）

```go
package main

import "fmt"

func main() {
	var i any = "Hello, Go!"

	// string 型として取り出す
	s := i.(string)
	fmt.Println("文字列:", s)

	// 実際の型と異なる型（int）を指定すると実行時に panic が発生する
	// n := i.(int) // panic: interface conversion: interface {} is string, not int
}
```

#### 2. 安全な書き方（カンマ・オーケー・イディオム）

型が一致するかどうか分からない場合は、\*\*2つ目の戻り値 `ok`（`bool` 型）\*\*を受け取ることで、`panic` を防ぎながら安全にチェックできます。

```go
package main

import "fmt"

func printIfString(v any) {
	if s, ok := v.(string); ok {
		fmt.Printf("文字列です: %q (長さ: %d)\n", s, len(s))
	} else {
		fmt.Printf("文字列ではありません（実際の型: %T）\n", v)
	}
}

func main() {
	printIfString("Gopher")
	printIfString(123)
}
```

##### 実行結果

```text
文字列です: "Gopher" (長さ: 6)
文字列ではありません（実際の型: int）
```

##### ポイント

* `v, ok := i.(T)` の形式を覚えておくと、予期しない型が渡されたときでもプログラムを落とさずに処理できます。

---

### 4-4-2 switch typeで型ごとに処理を実行しよう

格納されている可能性のある型が複数ある場合、`if` と型アサーションを何重にも書く代わりに **`switch v := i.(type)`**（型スイッチ）を使うと、型ごとの分岐を非常にすっきり記述できます。

#### サンプルコード

```go
package main

import "fmt"

func checkType(i any) {
	// i.(type) は switch 文の中でのみ使用できる特別な構文
	switch v := i.(type) {
	case int:
		// この case 内では v は int 型として扱える
		fmt.Printf("整数型 (int): %d（2倍すると %d）\n", v, v*2)
	case string:
		// この case 内では v は string 型として扱える
		fmt.Printf("文字列型 (string): %q\n", v)
	case bool:
		fmt.Printf("論理値型 (bool): %v\n", v)
	case nil:
		fmt.Println("値が nil です")
	default:
		fmt.Printf("その他の型 (%T): %v\n", v, v)
	}
}

func main() {
	checkType(42)
	checkType("Hello")
	checkType(true)
	checkType(nil)
	checkType(3.14)
}
```

#### 実行結果

```text
整数型 (int): 42（2倍すると 84）
文字列型 (string): "Hello"
論理値型 (bool): true
値が nil です
その他の型 (float64): 3.14
```

#### ポイント

* **`i.(type)` は `switch` 文専用**：通常の式や `if` 文の中では使えません。
* **各 `case` 内で型変換が済んでいる**：`case int:` のブロック内では、変数 `v` はすでに `int` 型になっているため、`v * 2` のような型固有の演算やメソッド呼び出しをそのまま行えます。
* **複数型をまとめる場合**：`case int, float64:` のようにカンマで複数の型をまとめた場合、その `case` 内での `v` は元のインターフェース型のままになる点に注意しましょう。

## 4-5 Stringerで表示内容を変更しよう

Go言語の標準ライブラリ `fmt` パッケージには、**`Stringer`** という非常に有名なインターフェースが用意されています。これを実装することで、`fmt.Println` などで値を出力したときの表示内容を自由にカスタマイズできます。

---

### 4-5-1 Stringerインターフェースを利用しよう

`fmt.Stringer` インターフェースは、次のように定義されています。

```go
type Stringer interface {
	String() string
}
```

自分の定義した構造体などの型に **`String() string`** メソッドを定義するだけで、暗黙的に `fmt.Stringer` を実装したことになります（ダックタイピング）。

#### サンプルコード

```go
package main

import "fmt"

// User 構造体
type User struct {
	Name string
	Age  int
}

// String メソッドを実装する（fmt.Stringer を満たす）
func (u User) String() string {
	return fmt.Sprintf("ユーザー名: %s（%d歳）", u.Name, u.Age)
}

func main() {
	u := User{Name: "Alice", Age: 25}

	// fmt.Println や %v / %s で自動的に String() が呼ばれる
	fmt.Println(u)
	fmt.Printf("詳細: %v\n", u)

	// 元の構造体の中身を確認したい場合は %+v や %#v を使う
	fmt.Printf("構造体そのまま: %#v\n", u)
}
```

#### 実行結果

```text
ユーザー名: Alice（25歳）
詳細: ユーザー名: Alice（25歳）
構造体そのまま: main.User{Name:"Alice", Age:25}
```

#### ポイント

* **デバッグやログ出力が読みやすくなる** `String()` を実装していないと `{Alice 25}` のように値だけが並びますが、実装しておくことで人間にとって分かりやすい形式で出力できます。
* **無限ループに注意** `String()` メソッドの中で `fmt.Sprintf("%v", u)` のように自分自身（`u`）をそのままフォーマットすると、再び `String()` が呼ばれて\*\*無限ループ（スタックオーバーフロー）\*\*になります。内部では `u.Name` や `u.Age` のように各フィールドを直接参照して文字列を組み立てましょう。
* **値レシーバーかポインターレシーバーか**
  * **値レシーバー** `(u User)` で定義すれば、`User` 型でも `*User` 型（ポインタ）でも `String()` が呼ばれます。
  * ポインターレシーバー `(u *User)` で定義すると、値そのまま（`User`）を `fmt.Println` に渡したときには呼ばれないため、特別な理由がない限り値レシーバーにするのがおすすめです。

## 4-6 カスタムエラーを作成しよう

Go言語では、`errors.New` や `fmt.Errorf` で簡易的なエラーを作成できますが、**「エラーコードや発生箇所などの追加情報を持たせたい」「呼び出し元で特定のエラーを型で判別したい」といった場合には、独自の構造体で**カスタムエラーを作成します。

---

### 4-6-1 errorインターフェースでカスタムエラーを作成しよう

Go言語の組み込み型 `error` は、実は次のように定義されたシンプルなインターフェースです。

```go
type error interface {
	Error() string
}
```

つまり、自作の構造体に **`Error() string` メソッドを定義するだけ**で、その型は `error` インターフェースを満たし、エラーとして扱えるようになります。

#### サンプルコード

```go
package main

import "fmt"

// カスタムエラー構造体の定義（追加情報として StatusCode と Message を持つ）
type APIError struct {
	StatusCode int
	Message    string
}

// Error() string メソッドを実装して error インターフェースを満たす
func (e APIError) Error() string {
	return fmt.Sprintf("APIエラー (ステータス %d): %s", e.StatusCode, e.Message)
}

// カスタムエラーを返す関数
func fetchUser(id int) error {
	if id <= 0 {
		return APIError{
			StatusCode: 400,
			Message:    "ユーザーIDは1以上を指定してください",
		}
	}
	return nil
}

func main() {
	err := fetchUser(-1)
	if err != nil {
		// fmt.Println に渡すと自動的に Error() が呼ばれる
		fmt.Println(err)
	}
}
```

#### 実行結果

```text
APIエラー (ステータス 400): ユーザーIDは1以上を指定してください
```

#### ポイント

* **命名の慣習**：カスタムエラーの型名には末尾に **`Error`** を付けるのが Go言語の一般的な慣習です（例：`APIError`, `ValidationError`）。
* **追加情報の活用**：呼び出し元で `errors.As` や型アサーションを使えば、`e.StatusCode` のような構造体固有のフィールドを取り出して、エラーの種類に応じた分岐処理を行えます。

---

### 4-6-2 エラーをポインタで返そう

カスタムエラーを返す際は、値レシーバーではなく**ポインターレシーバー `(e *APIError)` で `Error()` を実装し、関数の戻り値でも `&APIError{...}` のようにポインタで返す**のが Go言語の標準的なベストプラクティスです。

#### サンプルコード

```go
package main

import (
	"errors"
	"fmt"
)

type UserNotFoundError struct {
	UserID int
}

// ポインターレシーバーで Error() を実装
func (e *UserNotFoundError) Error() string {
	return fmt.Sprintf("ユーザーID %d が見つかりません", e.UserID)
}

// ポインタ (&UserNotFoundError{...}) を error 型として返す
func findUser(id int) (string, error) {
	if id == 999 {
		return "", &UserNotFoundError{UserID: id}
	}
	return "Alice", nil
}

func main() {
	_, err := findUser(999)
	if err != nil {
		fmt.Println("エラー:", err)

		// errors.As を使ってポインタ型のカスタムエラーを判定・取得する
		var notFoundErr *UserNotFoundError
		if errors.As(err, &notFoundErr) {
			fmt.Printf("対象ID: %d の再登録処理などを行えます\n", notFoundErr.UserID)
		}
	}
}
```

#### 実行結果

```text
エラー: ユーザーID 999 が見つかりません
対象ID: 999 の再登録処理などを行えます
```

#### ポインタで返す2つの理由

1. **比較（`==`）による意図しない一致を防ぐため** 値レシーバーで実装された構造体エラーは、`e1 == e2` で比較したときに「フィールドの値が同じ」なら別々の場所で発生したエラーでも同じものとみなされてしまいます。ポインタであれば**メモリアドレスごとに異なるエラー**として区別されます。
2. **メモリ効率** エラー構造体に多くのフィールドやスタックトレース情報を含めても、ポインタであればアドレスの受け渡しだけで済むためコピーのコストがかかりません。

#### 注意点：型付き `nil` の罠

関数の戻り値の型が `error` のとき、カスタムエラーのポインタ変数が `nil` のまま `return err` と返してしまうと、**`error` インターフェースとしては「型情報が入っている」ため `err != nil` が `true` になってしまいます**。エラーがないときは必ず **`return nil`** と明示的に返すようにしましょう。
