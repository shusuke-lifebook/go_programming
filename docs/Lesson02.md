# Lesson 2 ステートメント
- 条件分岐のif文や繰り返し処理のfor文など、Goの基本的なステートメントについて学習する

## 2-1 if文で条件分岐の処理を実行しよう

`if` 文は、指定した条件が `true`（真）か `false`（偽）かによって、実行する処理を切り替えるための構文です。

---

### 2-1-1 if文で条件分岐のプログラムを作ろう

Go言語の `if` 文は、**条件式を丸括弧 `()` で囲まない**のが特徴です。また、処理が1行であっても**波括弧 `{}` は必ず記述**する必要があります。

#### 基本構文

```go
if 条件式 {
	// 条件が true のときに実行される処理
}
```

#### サンプルコード

```go
package main

import "fmt"

func main() {
	score := 80

	if score >= 70 {
		fmt.Println("合格です！")
	}

	// else を使うと、条件が false のときの処理も書ける
	age := 16
	if age >= 18 {
		fmt.Println("成人です")
	} else {
		fmt.Println("未成年です")
	}
}
```

#### 実行結果

```text
合格です！
未成年です
```

#### ポイント

* Go言語では、条件式に `bool` 型以外の値（例：`if 1` や `if str`）を指定するとコンパイルエラーになります。必ず比較演算子（`==`, `!=`, `<`, `>`, `<=`, `>=`）や論理値を使う必要があります。

---

### 2-1-2 複数条件がある場合

3つ以上のパターンに分岐させたい場合は `else if` を使用します。また、1つの条件式の中で複数の条件を組み合わせたい場合は、論理演算子（`&&` や `||`）を使用します。

#### 1. `else if` を使った分岐

```go
package main

import "fmt"

func main() {
	score := 75

	if score >= 90 {
		fmt.Println("評価: S")
	} else if score >= 80 {
		fmt.Println("評価: A")
	} else if score >= 70 {
		fmt.Println("評価: B")
	} else {
		fmt.Println("評価: C")
	}
}
```

##### 実行結果

```text
評価: B
```

#### 2. 論理演算子（`&&`, `||`）で条件を組み合わせる

```go
package main

import "fmt"

func main() {
	age := 25
	hasTicket := true

	// && (AND): 両方の条件を満たす場合
	if age >= 20 && hasTicket {
		fmt.Println("入場できます")
	}

	// || (OR): どちらかの条件を満たす場合
	day := "Sunday"
	if day == "Saturday" || day == "Sunday" {
		fmt.Println("週末です")
	}
}
```

##### ポイント

* `if ... else if ... else` は**上から順番に評価**され、最初に `true` になったブロックだけが実行されます。

---

### 2-1-3 if文の条件式で変数を宣言しよう

Go言語では、`if` 文の条件式の前に\*\*簡易文（変数の宣言や関数の呼び出し）\*\*を記述できます。簡易文と条件式はセミコロン `;` で区切ります。

#### 基本構文

```go
if 変数の宣言; 条件式 {
	// 変数はこの if ブロック内（および else if / else 内）でのみ有効
}
```

#### サンプルコード

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	// 文字列を数値に変換し、その結果を if 文の中だけで使う
	if num, err := strconv.Atoi("123"); err != nil {
		fmt.Println("変換エラー:", err)
	} else {
		fmt.Println("変換成功:", num)
	}

	// ここでは num や err はスコープ外のため参照できない（コンパイルエラー）
	// fmt.Println(num)
}
```

#### 実行結果

```text
変換成功: 123
```

#### ポイント

* **変数のスコープを最小限にできる** エラーチェック（`if err := ...; err != nil`）やマップの存在確認（`if v, ok := m[key]; ok`）などで一時的に使う変数が外に漏れないため、コードがすっきりし、バグを防ぎやすくなります。
* `if` 文の中で宣言した変数は、対応する `else if` や `else` ブロックの中でも使用できます。


## 2-2 for文で処理を繰り返し実行しよう

## 2-3 swith文で条件に応じた処理を実行しよう

## 2-4 defer文で処理を遅らせて実行しよう

## 2-5 ログを出力しよう

## 2-6 エラーハンドリングしよう

## 2-7 panicとrecover