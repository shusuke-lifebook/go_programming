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

Go言語には `while` 文や `do-while` 文がなく、**繰り返し処理はすべて `for` 文**で記述します。シンプルで柔軟な構文が特徴です。

---

### 2-2-1 for文による繰り返し処理を作ろう

Go言語の `for` 文も `if` 文と同様に、**丸括弧 `()` は不要**で、**波括弧 `{}` は必須**です。

#### 基本構文

```go
for 初期化文; 条件式; 後処理文 {
	// 繰り返す処理
}
```

#### サンプルコード

```go
package main

import "fmt"

func main() {
	for i := 0; i < 5; i++ {
		fmt.Println("カウント:", i)
	}
}
```

#### 実行結果

```text
カウント: 0
カウント: 1
カウント: 2
カウント: 3
カウント: 4
```

#### ポイント

* 初期化文で宣言した変数 `i` のスコープは、`for` ブロック内のみです。

---

### 2-2-2 continue文で次の繰り返しに進む処理を作ろう

`continue` 文を使うと、**それ以降の処理をスキップして次のループ（繰り返し）へ進む**ことができます。

#### サンプルコード

```go
package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		// 偶数のときはスキップして次の繰り返しへ
		if i%2 == 0 {
			continue
		}
		fmt.Println("奇数:", i)
	}
}
```

#### 実行結果

```text
奇数: 1
奇数: 3
奇数: 5
```

---

### 2-2-3 break文で繰り返しを途中で抜けよう

`break` 文を使うと、**条件を満たした時点で `for` ループ自体を強制的に終了**して抜けることができます。

#### サンプルコード

```go
package main

import "fmt"

func main() {
	for i := 1; i <= 10; i++ {
		if i == 5 {
			fmt.Println("5に到達したので終了します")
			break
		}
		fmt.Println("現在の値:", i)
	}
}
```

#### 実行結果

```text
現在の値: 1
現在の値: 2
現在の値: 3
現在の値: 4
5に到達したので終了します
```

---

### 2-2-4 for文の省略記法を使おう

Go言語の `for` 文は、初期化文・条件式・後処理文をすべて省略できます。これにより、他言語の `while` 文や無限ループと同じ処理を記述できます。

#### 1. 条件式のみを書く（`while` 文のような使い方）

```go
package main

import "fmt"

func main() {
	count := 0
	for count < 3 {
		fmt.Println("count:", count)
		count++
	}
}
```

#### 2. 条件をすべて省略する（無限ループ）

```go
package main

import "fmt"

func main() {
	count := 0
	for {
		fmt.Println("ループ:", count)
		count++
		if count >= 3 {
			break // 必ず抜ける条件を用意する
		}
	}
}
```

---

### 2-2-5 rangeで繰り返しの処理を簡単に書こう

スライス・配列・マップ・文字列などの要素を順番に取り出して処理する場合は、`range` を使うと非常に簡潔に書けます。

#### サンプルコード

```go
package main

import "fmt"

func main() {
	// 1. スライス / 配列のループ
	fruits := []string{"Apple", "Banana", "Cherry"}
	for i, v := range fruits {
		fmt.Printf("[%d] %s\n", i, v)
	}

	// 値だけが必要な場合はインデックスを _（ブランク識別子）にする
	for _, v := range fruits {
		fmt.Println("果物:", v)
	}

	// 2. マップのループ
	scores := map[string]int{"Alice": 85, "Bob": 92}
	for name, score := range scores {
		fmt.Printf("%s: %d点\n", name, score)
	}

	// 3. 文字列のループ（1文字ずつ rune として取り出される）
	for i, r := range "Go言語" {
		fmt.Printf("位置 %d: %c\n", i, r)
	}
}
```

#### 実行結果（例）

```text
[0] Apple
[1] Banana
[2] Cherry
果物: Apple
果物: Banana
果物: Cherry
Alice: 85点
Bob: 92点
位置 0: G
位置 1: o
位置 2: 言
位置 5: 語
```

#### ポイント

* 文字列を `range` でループした場合、インデックス `i` はバイト位置、`r` は Unicode 文字（`rune`）になります。

## 2-3 switch文で条件に応じた処理を実行しよう

`switch` 文は、**1つの値や複数の条件に応じて処理を分かりやすく分岐させる**ための構文です。`if ... else if ... else` が長くなる場合に、`switch` を使うとコードの見通しが良くなります。

---

### 2-3-1 switch文で条件ごとの処理を作ろう

Go言語の `switch` 文には、\*\*`case` の末尾に `break` を書く必要がない（自動で抜ける）\*\*という大きな特徴があります。

#### 基本構文

```go
switch 評価する値 {
case 値1:
	// 値1に一致したときの処理
case 値2, 値3:
	// カンマ区切りで複数の値を指定できる
default:
	// どの case にも一致しなかったときの処理
}
```

#### サンプルコード

```go
package main

import "fmt"

func main() {
	day := "Saturday"

	switch day {
	case "Monday":
		fmt.Println("週の始まりです")
	case "Friday":
		fmt.Println("週末が近いです")
	case "Saturday", "Sunday":
		fmt.Println("休日です")
	default:
		fmt.Println("平日です")
	}
}
```

#### 実行結果

```text
休日です
```

#### ポイント

* **自動で `break` される**：他の言語のように次の `case` に処理が流れ落ちる（フォールスルーする）ことはありません。あえて次の `case` も実行したい場合のみ、末尾に `fallthrough` キーワードを書きます。
* **複数値の一致**：`case "Saturday", "Sunday":` のようにカンマで区切ることで、複数の値を1つの `case` にまとめられます。

---

### 2-3-2 変数宣言とswitch文をまとめて書こう

`if` 文と同様に、`switch` 文でも条件の前に\*\*簡易文（変数の宣言や関数の呼び出し）\*\*を記述できます。簡易文と評価する値はセミコロン `;` で区切ります。

#### サンプルコード

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	// os という変数を switch 文の中だけで使う
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("macOS で実行中です")
	case "linux":
		fmt.Println("Linux で実行中です")
	case "windows":
		fmt.Println("Windows で実行中です")
	default:
		fmt.Printf("その他のOS: %s\n", os)
	}

	// ここでは os はスコープ外のため参照できない（コンパイルエラー）
	// fmt.Println(os)
}
```

#### ポイント

* 一時的にしか使わない変数のスコープを `switch` ブロック内に限定できるため、コードがすっきりし、意図しない変数の再利用を防げます。

---

### 2-3-3 条件式を書かないswitch文を作ろう

Go言語の `switch` 文は、評価する値を省略して **`switch { ... }`** と書くことができます。この場合、`switch true { ... }` と同じ意味になり、各 `case` に自由な条件式を記述できます。

#### サンプルコード

```go
package main

import "fmt"

func main() {
	score := 82

	// switch の後ろに条件式を書かない
	switch {
	case score >= 90:
		fmt.Println("評価: S")
	case score >= 80:
		fmt.Println("評価: A")
	case score >= 70:
		fmt.Println("評価: B")
	default:
		fmt.Println("評価: C")
	}
}
```

#### 実行結果

```text
評価: A
```

#### ポイント

* **長い `if ... else if ... else` の代替になる** 条件式が上から順番に評価され、最初に `true` になった `case` だけが実行されます。複雑な条件分岐を見やすく整理したいときに非常に便利です。


## 2-4 defer文で処理を遅らせて実行しよう

`defer` 文は、\*\*指定した関数の実行を、その関数を囲む周囲の関数が終了する直前まで遅らせる（遅延実行する）\*\*ための構文です。

ファイルやデータベース接続のクローズ処理、ロックの解放など、「処理が終わったら必ず実行したい後片付け」を書くときに非常に便利です。

---

### 2-4-1 defer文で処理を実行しよう

関数の呼び出しの前に `defer` キーワードを付けるだけで、その処理は現在の関数が `return` する直前（または終了する直前）まで実行されません。

#### サンプルコード

```go
package main

import "fmt"

func main() {
	// defer を付けた処理は main 関数が終わる直前に実行される
	defer fmt.Println("最後に実行されます（defer）")

	fmt.Println("1. 最初の処理")
	fmt.Println("2. 次の処理")
}
```

#### 実行結果

```text
1. 最初の処理
2. 次の処理
最後に実行されます（defer）
```

#### 複数の `defer` を書いた場合（LIFO：後入れ先出し）

`defer` を複数書いた場合は、\*\*後に書いたものから逆順（スタック構造：LIFO）\*\*で実行されます。

```go
package main

import "fmt"

func main() {
	fmt.Println("開始")
	for i := 1; i <= 3; i++ {
		defer fmt.Println("defer:", i)
	}
	fmt.Println("終了")
}
```

##### 実行結果

```text
開始
終了
defer: 3
defer: 2
defer: 1
```

#### ポイント

* **引数は `defer` が書かれた時点で評価される** 遅延されるのは「関数の実行」だけです。引数に渡した変数の値は、`defer` 文を通過したその瞬間の値が使われます。

---

### 2-4-2 defer文でファイルの閉じ忘れを防ごう

`defer` の最も代表的な使い道が、\*\*ファイル操作などのリソース解放（クローズ処理）\*\*です。ファイルを開いた直後に `defer file.Close()` と書いておくことで、途中でエラーが起きて `return` しても、確実にファイルを閉じることができます。

#### サンプルコード

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	// ファイルを開く
	file, err := os.Open("sample.txt")
	if err != nil {
		fmt.Println("ファイルを開けませんでした:", err)
		return
	}
	// 開いた直後に閉じ処理を予約する（閉じ忘れ防止）
	defer file.Close()

	// ファイルの読み込み処理（例：先頭100バイトを読む）
	buf := make([]byte, 100)
	n, err := file.Read(buf)
	if err != nil {
		fmt.Println("読み込みエラー:", err)
		return // ここで早期リターンしても、直前に defer file.Close() が実行される
	}

	fmt.Println("内容:", string(buf[:n]))
}
```

#### ポイント

* **エラーチェックの後に `defer` を書く** `os.Open` が失敗したとき、`file` は `nil` になっています。そのため、必ず `if err != nil` でエラーを確認した**後**に `defer file.Close()` を書くのが鉄則です。
* **処理の見通しが良くなる** 「開く処理（`Open`）」と「閉じる処理（`Close`）」を隣り合って書けるため、関数の最後に長く処理が続いたとしても閉じ忘れを防ぎやすくなります。

## 2-5 ログを出力しよう

Go言語でアプリケーションの動作状況やエラーを記録するには、標準ライブラリの `log` パッケージを使います。`fmt.Println` と異なり、**日時などの情報を自動で付与して出力できる**のが特徴です。

---

### 2-5-1 logパッケージでログを出力しよう

`log` パッケージには、用途に応じていくつかの出力関数が用意されています。デフォルトでは標準エラー出力（コンソール）に出力されます。

#### 主なログ出力関数

| 関数 | 説明 |
| :--- | :--- |
| `log.Print` / `log.Println` / `log.Printf` | 日時などを付けてログを出力する（`fmt` パッケージと同様の使い方） |
| `log.Fatal` / `log.Fatalln` / `log.Fatalf` | ログを出力した直後に `os.Exit(1)` を呼び出し、**プログラムを終了**させる |
| `log.Panic` / `log.Panicln` / `log.Panicf` | ログを出力した直後に `panic()` を呼び出す |

#### サンプルコード

```go
package main

import "log"

func main() {
	// 基本的なログ出力
	log.Println("アプリケーションを開始しました")

	// フォーマットを指定したログ出力
	user := "Alice"
	log.Printf("ユーザー %s がログインしました\n", user)

	// プレフィックスや出力形式（フラグ）のカスタマイズ
	log.SetPrefix("[INFO] ")
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	log.Println("カスタマイズされたログ出力")

	// 致命的なエラー時にログを出して終了する例
	// log.Fatal("設定ファイルが見つかりません。終了します。")
}
```

#### 実行結果（例）

```text
2026/12/28 14:17:00 アプリケーションを開始しました
2026/12/28 14:17:00 ユーザー Alice がログインしました
[INFO] 2026/12/28 14:17:00 main.go:16: カスタマイズされたログ出力
```

#### ポイント

* **`log.Fatal` に注意**：`log.Fatal` は `os.Exit(1)` を呼ぶため、**`defer` で予約した処理は実行されずに終了**します。通常の関数内でのエラー処理には使わず、`main` 関数での起動時エラーなどに限定して使うのが基本です。

---

### 2-5-2 ログをファイルに書き込もう

`log.SetOutput` を使うと、ログの出力先をコンソールからファイル（や任意の `io.Writer`）に切り替えることができます。

#### サンプルコード

```go
package main

import (
	"io"
	"log"
	"os"
)

func main() {
	// ログファイルを開く（なければ作成、追記モード、書き込み権限）
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("ログファイルを開けませんでした: %v", err)
	}
	// 関数終了時にファイルを確実に閉じる
	defer file.Close()

	// パターン1: ファイルのみにログを出力する
	// log.SetOutput(file)

	// パターン2: 標準出力とファイルの両方に同時に出力する
	multiWriter := io.MultiWriter(os.Stdout, file)
	log.SetOutput(multiWriter)

	// いつも通り log パッケージの関数を呼ぶだけでファイルに書き込まれる
	log.Println("サーバーを起動しました")
	log.Println("処理が正常に完了しました")
}
```

#### `os.OpenFile` のフラグ解説

| フラグ | 意味 |
| :--- | :--- |
| `os.O_CREATE` | ファイルが存在しない場合は新しく作成する |
| `os.O_WRONLY` | 書き込み専用で開く |
| `os.O_APPEND` | 既存のファイル内容を消さず、末尾に追記する |

#### ポイント

* **`io.MultiWriter` が便利**：開発中はコンソールでもログを確認しつつ、ファイルにも残しておきたい場合、`io.MultiWriter(os.Stdout, file)` を `log.SetOutput` に渡すと一括で出力できて便利です。
* **閉じ忘れ防止**：ファイルを開いた直後に `defer file.Close()` を書くのを忘れないようにしましょう。

## 2-6 エラーハンドリングしよう

Go言語には、他の多くの言語（JavaやPythonなど）にあるような **`try-catch` による例外処理の仕組みがありません**。その代わりに、**関数の戻り値として `error` 型を返し、呼び出し元で明示的にチェックする**というシンプルな設計になっています。

---

### 2-6-1 Goでエラーハンドリングをしよう

Go言語では、処理に失敗する可能性のある関数は最後の戻り値として `error` 型を返します。エラーがなかった場合は `nil`、エラーが発生した場合は具体的なエラー内容が返ります。

#### 1. 基本のエラーチェック（`if err != nil`）

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	// 文字列を整数に変換する（失敗する可能性がある）
	num, err := strconv.Atoi("abc")
	if err != nil {
		// エラーが発生したときの処理
		fmt.Println("変換エラー:", err)
		return
	}

	// エラーがなかった場合のみここに到達する
	fmt.Println("変換成功:", num)
}
```

##### 実行結果

```text
変換エラー: strconv.Atoi: parsing "abc": invalid syntax
```

---

#### 2. 自作関数でエラーを返す（`errors.New` / `fmt.Errorf`）

自分で定義した関数からエラーを返す場合は、標準ライブラリの `errors.New` または `fmt.Errorf` を使ってエラー値を作成します。

```go
package main

import (
	"errors"
	"fmt"
)

// 割り算を行う関数（0除算の場合はエラーを返す）
func divide(a, b int) (int, error) {
	if b == 0 {
		// 固定メッセージのエラーを作成
		return 0, errors.New("0で割ることはできません")
	}
	return a / b, nil // 成功時は error に nil を返す
}

// ユーザー年齢のバリデーション（値を埋め込んでエラーを返す）
func checkAge(age int) error {
	if age < 0 {
		// フォーマットを指定してエラーを作成
		return fmt.Errorf("不正な年齢が指定されました: %d", age)
	}
	return nil
}

func main() {
	// divide の呼び出し
	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("divideエラー:", err)
	} else {
		fmt.Println("結果:", result)
	}

	// checkAge の呼び出し
	if err := checkAge(-5); err != nil {
		fmt.Println("checkAgeエラー:", err)
	}
}
```

##### 実行結果

```text
divideエラー: 0で割ることはできません
checkAgeエラー: 不正な年齢が指定されました: -5
```

---

#### 3. 押さえておきたいポイント

* **エラーを無視しない** `num, _ := strconv.Atoi("abc")` のようにブランク識別子 `_` でエラーを握りつぶすのは、特別な理由がない限り避けるのが基本です。必ず `if err != nil` でチェックする習慣をつけましょう。
* **エラーメッセージは小文字で始め、句読点を付けない** Go言語の慣習として、エラーメッセージは他のエラーと連結して表示することが多いため、先頭を小文字にし、末尾に `.`（ピリオド）や `。` を付けないのが一般的です（英語の場合）。
* **エラーのラップ（`%w`）** `fmt.Errorf("読み込みに失敗しました: %w", err)` のように `%w` を使うと、元のエラー情報を保持したまま新しいメッセージを追加して呼び出し元に返すことができます。
* **正常系をネストさせない（早期リターン）** `if err != nil { return ... }` のようにエラー時にすぐ関数を抜ける書き方を徹底すると、正常な処理がインデントの浅い位置に並び、コードが非常に読みやすくなります。

## 2-7 panicとrecover

Go言語では通常のエラーは `error` 型で返して処理するのが基本ですが、**プログラムを続行できない致命的な異常**が発生したときのために、`panic` と `recover` という仕組みが用意されています。

---

### 2-7-1 panicでプログラムを強制終了させよう

`panic` は、実行時エラーを発生させて**現在の関数の処理を中断し、呼び出し元へ遡りながらプログラムを強制終了**させる組み込み関数です。

配列の範囲外アクセスや `nil` ポインタ参照などの実行時エラーでも自動的に `panic` が発生しますが、`panic("メッセージ")` のように明示的に呼び出すこともできます。

#### サンプルコード

```go
package main

import "fmt"

func main() {
	fmt.Println("1. プログラム開始")

	// defer は panic が発生しても実行される
	defer fmt.Println("defer: 終了前の後片付け")

	// 致命的な異常が発生したと想定して panic を起こす
	panic("致命的なエラーが発生しました！")

	// これ以降の処理は実行されない
	fmt.Println("2. この行は実行されません")
}
```

#### 実行結果

```text
1. プログラム開始
defer: 終了前の後片付け
panic: 致命的なエラーが発生しました！

goroutine 1 [running]:
main.main()
	.../main.go:12 +0x95
exit status 2
```

#### ポイント

* **`defer` は実行される**：`panic` が発生しても、その時点で登録されていた `defer` の処理は順番に実行されてから終了します。そのため、ファイルや接続のクローズ処理などは安全に行われます。
* **通常のエラー処理には使わない**：Go言語では、`error` を返して呼び出し元で処理するのが鉄則です。`panic` は「設定ファイルが壊れていて起動すらできない」「プログラムのバグで絶対に起こり得ない状態になった」といった場面に限定して使います。

---

### 2-7-2 発生したpanicをrecoverで処理しよう

`recover` は、**発生した `panic` を捕捉（キャッチ）し、プログラムの強制終了を防いで通常の実行フローに戻す**ための組み込み関数です。

`recover` は、必ず **`defer` で登録した関数の中**で呼び出す必要があります。

#### サンプルコード

```go
package main

import "fmt"

func riskyOperation() {
	// defer 内で recover() を呼び出して panic を捕捉する
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("panicを回復しました:", r)
		}
	}()

	fmt.Println("危険な処理を実行中...")
	panic("予期しないエラーが発生！")

	// panic 以降の処理は実行されない
	fmt.Println("ここは実行されません")
}

func main() {
	fmt.Println("1. main開始")

	riskyOperation()

	// panic が recover されたため、main の処理は続行される
	fmt.Println("2. main正常終了")
}
```

#### 実行結果

```text
1. main開始
危険な処理を実行中...
panicを回復しました: 予期しないエラーが発生！
2. main正常終了
```

#### ポイント

* **`recover()` の戻り値**：
  * `panic` が発生していない場合：`nil` を返します。
  * `panic` が発生した場合：`panic(...)` に渡された値（エラーメッセージなど）を返します。
* **必ず `defer` の中の関数から直接呼ぶ**：通常の処理の中や、`defer` からさらに呼んだ別の関数の奥で `recover()` を呼んでも捕捉できません。必ず `defer func() { ... }()` の形式で記述します。
* **使いどころ**：HTTPサーバーで1つのリクエスト処理中に予期せぬ `panic` が起きても、サーバー全体を落とさないようにミドルウェアで `recover` する、といった用途でよく使われます。
