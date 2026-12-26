# Lesson 1 Goの基本
- Goの基本的な書き方からデータや変数の扱い方、関数の作り方などを見ていく
- 変数や関数は以降のLessonでも使うので、Goならではのプログラミングをおさえておきましょう！

## 1-1 基本的な処理の流れを学ぼう
- Goの基本的なコードの書き方と処理について説明する
- Goはパッケージという単位でソースコードを管理する
- 多くの組み込み関数はパッケージのインポート(読み込み)が必要となる。

### 1-1-1 main関数とinit関数の働きをしろう
- **main関数**: 特別な関数でコードを実行したときに最初に呼び出される
- **関数の呼び出し**:
  - 関数の定義**func**の後に関数名(){}と続け、実行したい処理を{}の中に記載する。
  - 定義した関数は、関数名()で呼び出せる。
- **init関数**: 
  - init関数が定義されている場合、main関数より先に呼び出される。
  - init関数は変数の多いコードで初期設定を行うときなどに利用する
- **コメントアウト**:
  - コメントアウトの書き方２つある
    - 行頭に//をつける方法
    - 複数の行を/**/で囲む方法
### 1-1-2 複数のパッケージをインポートしよう
- Goにはさまざまな標準パッケージが用意されており、複数のパッケージを利用する場面がある。
- 複数のパッケージをインポートする場合は、import の後に()をつけ、()内に改行で区切りってパッケージ名を記述する。
- [標準パッケージの一覧](https://pkg.go.dev/std)
- パッケージや関数の情報は、VSCodeのターミナルにコマンドを入力して確認することができる。
- ターミナルで、「go doc パッケージ名」 or 「go doc パッケージ名　関数名」と入力する
  - go doc fmt Println
  - go doc os/user Current

## 1-2 変数の作り方をマスターしよう
- 変数は、数値や文字列など何らかのデータを入れる箱のようなもの。
- 変数を作ることを「宣言」、変数にデータを入れることを「代入」という
- データに種類があり、変数を宣言するときに代入したいデータの種類を指定する

### 1-2-1 変数を宣言しよう
- 変数の宣言には**var**を使う。
- varの後に変数名とデータの種類を表すデータ型を書く
- 宣言と同時に初期化したい場合は、続けて=(イコール)と代入して値を書く
- **宣言した変数はコード内で必ず使うこと**
  - 使用していない場合、エラーになる。
- 　同じ型の変数を宣言する場合は、1行に纏めて記述することができる。
  ```go
  package main

  import "fmt"

  func main() {
    var i int = 1
    var t, f bool = true, false
    fmt.Println(i, t, f)
  }
  ```
  - **複数の変数を宣言する**
    - varの後に()をつけ、()内で複数の変数を宣言できる
      ```go
      package main

      import "fmt"

      func main() {
        var (
          i    int     = 1
          f64  float64 = 1.2
          s    string  = "test"
          t, f bool    = true, false
        )
        fmt.Println(i, f64, s, t, f)
      }

      ```

- **短縮変数宣言**
  - varを省略して変数を宣言することできる。
  - 変数名と値を:=(コロンとイコール)でつなげるだけ、例えば「xi := 1」とすると、int型の変数xiが定義され、xiに1が代入される。
    ```go
    package main

    import "fmt"

    func main() {
      xi := 1
      xf64 := 1.2
      xs := "test"
      xt, xf := true, false
      fmt.Println(xi, xf64, xs, xt, xf)
    }
    ```
- **宣言方法の使い分け**
  - var 関数の外で定義することができる。複数の関数から呼び出せる。
  - 短縮変数宣言は、関数の中でしか使用できない。

### 1-2-2 constを使って定数を宣言しよう
- 定数は**const**を使って宣言できる。
- const宣言した値は後から代入できない、宣言と同時に初期化する。
- 定数はプログラム上で書き換える必要がない場合に使用する
  ```go
  package main

  import "fmt"

  const Pi = 3.14

  const (
    Username = "test_user"
    Password = "test_pass"
  )

  func main() {
    fmt.Println(Pi, Username, Password)
  }

  ```
- **constとオバーフロー**
  - 変数の宣言と初期化時に扱える値の範囲を超えたことを表すエラー「オーバーフロー(overflows)」が発生する

## 1-3 データ型について学ぼう
- データ型とはコードで扱うデータの種類のこと。
- 数値はint型、浮動小数点はfloat型、文字列はstring型、真偽値はbool型
- Goにはどのようなデータ型があるのか見ていこう

### 1-3-1 数値型の基本を知ろう

Go言語の数値型は、大きく分けて**整数型**、**浮動小数点型**、**複素数型**の3種類があります。メモリサイズや符号の有無を明示的に指定して扱うのが特徴です。

#### 1. 整数型（Integer）

符号付き（負の数を扱える）と符号なし（0以上のみ）があります。

| 型        | サイズ             | 表現できる範囲     | 備考                                 |
| :-------- | :----------------- | :----------------- | :----------------------------------- |
| `int8`    | 8bit (1Byte)       | \-128 ～ 127       | 符号付き                             |
| `int16`   | 16bit (2Byte)      | \-32,768 ～ 32,767 | 符号付き                             |
| `int32`   | 32bit (4Byte)      | 約 -21億 ～ 21億   | 符号付き（エイリアス: `rune`）       |
| `int64`   | 64bit (8Byte)      | 約 -922京 ～ 922京 | 符号付き                             |
| `uint8`   | 8bit (1Byte)       | 0 ～ 255           | 符号なし（エイリアス: `byte`）       |
| `uint16`  | 16bit (2Byte)      | 0 ～ 65,535        | 符号なし                             |
| `uint32`  | 32bit (4Byte)      | 0 ～ 約42億        | 符号なし                             |
| `uint64`  | 64bit (8Byte)      | 0 ～ 約1,844京     | 符号なし                             |
| `int`     | 32bit または 64bit | 環境に依存         | 通常の整数計算で最もよく使う         |
| `uint`    | 32bit または 64bit | 環境に依存         | 符号なし整数                         |
| `uintptr` | 32bit または 64bit | 環境に依存         | ポインタを格納するための符号なし整数 |

* **エイリアス（別名）型**
  * `byte`：`uint8` の別名。バイナリデータやASCII文字の扱いに使います。
  * `rune`：`int32` の別名。Unicodeのコードポイント（1文字）を表すときに使います。

---

#### 2. 浮動小数点型（Floating-Point）

小数を含む数値を扱うための型です。IEEE 754規格に準拠しています。

| 型        | サイズ        | 精度・特徴                                                 |
| :-------- | :------------ | :--------------------------------------------------------- |
| `float32` | 32bit (4Byte) | 単精度浮動小数点数（有効桁数：約7桁）                      |
| `float64` | 64bit (8Byte) | 倍精度浮動小数点数（有効桁数：約15桁）。**Goのデフォルト** |

```go
var f1 float32 = 3.14
f2 := 3.14 // 型推論では float64 になる
```

---

#### 3. 複素数型（Complex）

実部と虚部からなる複素数を扱うための型です。

| 型           | 構成          | 備考                                             |
| :----------- | :------------ | :----------------------------------------------- |
| `complex64`  | `float32` × 2 | 実部・虚部がともに `float32`                     |
| `complex128` | `float64` × 2 | 実部・虚部がともに `float64`。**Goのデフォルト** |

```go
c := 1 + 2i           // complex128
c2 := complex(1, 2)   // 組み込み関数での生成
fmt.Println(real(c))  // 実部: 1
fmt.Println(imag(c))  // 虚部: 2
```

---

#### 4. 押さえておきたい基本ルール

* **暗黙の型変換はない** 異なる数値型同士（例：`int` と `int64`、`int` と `float64`）では、そのまま計算できません。必ず明示的に型変換を行います。

  ```go
  var a int = 10
  var b float64 = 2.5
  // c := a + b // コンパイルエラー
  c := float64(a) + b // OK: 12.5
  ```
* **数値リテラルの書き方** 桁区切りにアンダースコア `_` が使えるほか、基数を指定して記述できます。

  ```go
  million := 1_000_000 // 見やすく区切る
  bin := 0b1010        // 2進数 (10)
  oct := 0o12          // 8進数 (10)
  hex := 0xA           // 16進数 (10)
  ```
* **ゼロ値** 初期値を指定せずに宣言した場合、すべての数値型の初期値（ゼロ値）は `0` になります。

---

#### 5. 演算子を使った数値の操作

Go言語では、算術演算子（`+`, `-`, `*`, `/`, `%`）を使って数値の計算を行います。

##### 主な算術演算子

| 演算子 | 説明               | 例              |
| :----: | :----------------- | :-------------- |
|  `+`   | 加算（足し算）     | `1 + 1` → `2`   |
|  `-`   | 減算（引き算）     | `10 - 1` → `9`  |
|  `*`   | 乗算（掛け算）     | `10 * 2` → `20` |
|  `/`   | 除算（割り算）     | `10 / 2` → `5`  |
|  `%`   | 剰余（割った余り） | `10 % 3` → `1`  |

##### サンプルコード

```go
package main

import "fmt"

func main() {
	fmt.Println("1 + 1 =", 1+1)
	fmt.Println("10 - 1 =", 10-1)
	fmt.Println("10 / 2 =", 10/2)
	fmt.Println("10 / 3 =", 10/3)
	fmt.Println("10.0 / 3 =", 10.0/3)
	fmt.Println("10 / 3.0 =", 10/3.0)
	fmt.Println("10 % 2 =", 10%2)
	fmt.Println("10 % 3 =", 10%3)
}
```

##### 実行結果

```text
1 + 1 = 2
10 - 1 = 9
10 / 2 = 5
10 / 3 = 3
10.0 / 3 = 3.3333333333333335
10 / 3.0 = 3.3333333333333335
10 % 2 = 0
10 % 3 = 1
```

##### 計算時のポイント

* **整数同士の割り算は小数点以下が切り捨てられる** `10 / 3` のように整数同士で除算すると、結果も整数になり小数点以下は切り捨てられます（`3` になります）。
* **小数を含む割り算** `10.0 / 3` や `10 / 3.0` のように、リテラル（直接記述した数値）のどちらかを小数にすると、結果も浮動小数点数（`float64`）として計算されます。
* **剰余演算子 `%`** `10 % 2` は割り切れるため `0`、`10 % 3` は余りの `1` を返します。なお、`%` は**整数型同士**でのみ使用できます。

---

#### 6. インクリメント・デクリメント

変数の値を `1` 増やす（インクリメント）または `1` 減らす（デクリメント）ための演算子です。

| 演算子 | 説明                      | 例    |
| :----: | :------------------------ | :---- |
|  `++`  | インクリメント（1増やす） | `n++` |
|  `--`  | デクリメント（1減らす）   | `n--` |

##### サンプルコード

```go
package main

import "fmt"

func main() {
	n := 10
	n++ // n = n + 1 と同じ
	fmt.Println("インクリメント後:", n)

	n-- // n = n - 1 と同じ
	fmt.Println("デクリメント後:", n)
}
```

##### 実行結果

```text
インクリメント後: 11
デクリメント後: 10
```

##### Go言語ならではの注意点

* **「文」であり「式」ではない** 他の言語（C言語やJavaなど）のように、`a := n++` や `fmt.Println(n++)` のように式の中で使うことはできません。必ず独立した1つの文として記述する必要があります。
* **前置記法はない** `++n` や `--n` のように変数の前に書くことはできず、コンパイルエラーになります。

---

#### 7. シフト演算

数値を2進数のビット列として扱い、指定したビット数だけ左右にずらす演算です。**整数型のみ**で使用できます。

| 演算子 | 説明     | 効果                                                                   |
| :----: | :------- | :--------------------------------------------------------------------- |
|  `<<`  | 左シフト | 左に $n$ ビットずらす（値が $2^n$ 倍になる）                           |
|  `>>`  | 右シフト | 右に $n$ ビットずらす（値が $\frac{1}{2^n}$ になり小数点以下切り捨て） |

##### サンプルコード

```go
package main

import "fmt"

func main() {
	x := 10 // 2進数で 1010

	fmt.Printf("元の値: %d (2進数: %b)\n", x, x)
	fmt.Printf("x << 1: %d (2進数: %b)\n", x<<1, x<<1) // 10100 (10 * 2 = 20)
	fmt.Printf("x << 2: %d (2進数: %b)\n", x<<2, x<<2) // 101000 (10 * 4 = 40)
	fmt.Printf("x >> 1: %d (2進数: %b)\n", x>>1, x>>1) // 101 (10 / 2 = 5)
	fmt.Printf("x >> 2: %d (2進数: %b)\n", x>>2, x>>2) // 10 (10 / 4 = 2)
}
```

##### 実行結果

```text
元の値: 10 (2進数: 1010)
x << 1: 20 (2進数: 10100)
x << 2: 40 (2進数: 101000)
x >> 1: 5 (2進数: 101)
x >> 2: 2 (2進数: 10)
```

##### ポイント

* **符号付き整数の右シフト** 符号付き整数（`int` など）で負の数を右シフトすると、符号を維持するために左端のビットは `1` で埋められます（算術シフト）。
* **符号なし整数の右シフト** 符号なし整数（`uint` など）を右シフトすると、左端のビットは `0` で埋められます（論理シフト）。
* **シフト数の制約** 右辺（シフトするビット数）に負の数を指定することはできません。

### 1-3-2 文字列型の基本を知ろう

* `"`（ダブルクォート）や `` ` ``（バッククォート）で囲んだ部分は文字列として扱われます。
  * **ダブルクォート `"`**：エスケープシーケンス（`\n` や `\t` など）が解釈されます。
  * **バッククォート `` ` ``**：生文字列リテラル（Raw string literal）として扱われ、改行やエスケープシーケンスもそのままの文字として出力されます。

---

#### 1. 文字列から指定した文字を取得する

Go言語では、文字列に対してインデックス `[i]` を指定することで、指定した位置のデータを取得できます。

```go
package main

import "fmt"

func main() {
	s := "Hello"

	// 1文字目（バイト値）を取得
	fmt.Println(s[0])         // 72（'H' のASCIIコード）
	fmt.Printf("%c\n", s[0])  // H
	fmt.Println(string(s[0])) // H

	// 日本語（マルチバイト文字）を扱う場合は rune スライスに変換する
	ja := "こんにちは"
	runes := []rune(ja)
	fmt.Println(string(runes[1])) // ん
}
```

##### ポイント

* `s[0]` で取得できるのは文字そのものではなく、\*\*バイト値（`uint8` / `byte`）\*\*です。文字として表示するには `string(s[0])` で変換するか、`fmt.Printf("%c", s[0])` を使います。
* 日本語などのマルチバイト文字は1文字で複数バイト使うため、インデックスで安全に文字を取り出すには `[]rune` 型に変換してからアクセスします。

---

#### 2. 文字列型の変数宣言

文字列型は `string` キーワードを使って宣言します。

```go
package main

import "fmt"

func main() {
	// 1. 型を明示して宣言
	var s1 string = "Hello"

	// 2. 型推論を使って宣言
	var s2 = "Go"

	// 3. 短縮変数宣言（関数内のみ）
	s3 := "World"

	// 4. 初期値なし（ゼロ値は空文字 ""）
	var s4 string

	fmt.Println(s1, s2, s3)
	fmt.Printf("ゼロ値: %q\n", s4) // ""
}
```

##### ポイント

* 初期値を指定せずに宣言した場合のゼロ値（初期値）は、空文字 `""` になります。
* Go言語の文字列は\*\*イミュータブル（不変）\*\*であるため、宣言後に `s1[0] = 'h'` のように特定の文字だけを直接書き換えることはできません。

---

#### 3. 文字列の置き換え

文字列は不変（イミュータブル）なため、内容を変更したい場合は標準パッケージの `strings` を使って新しい文字列を作成します。

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "apple, banana, apple"

	// 最初の1回だけ置き換える（第4引数に回数を指定）
	s1 := strings.Replace(s, "apple", "orange", 1)
	fmt.Println(s1) // orange, banana, apple

	// すべての該当箇所を置き換える（ReplaceAll または第4引数に -1）
	s2 := strings.ReplaceAll(s, "apple", "orange")
	fmt.Println(s2) // orange, banana, orange
}
```

##### ポイント

* `strings.Replace(元の文字列, 置換前, 置換後, 回数)`：指定した回数だけ置換します。回数に `-1` を指定するとすべて置換されます。
* `strings.ReplaceAll(元の文字列, 置換前, 置換後)`：一致するすべての箇所を置換します（`strings.Replace(..., -1)` のショートカット）。

---

#### 4. 文字列の改行

文字列に改行を含める方法は、大きく分けて2つあります。

```go
package main

import "fmt"

func main() {
	// 1. ダブルクォート内でエスケープシーケンス \n を使う
	s1 := "1行目\n2行目\n3行目"
	fmt.Println(s1)

	fmt.Println("---")

	// 2. バッククォート（生文字列リテラル）でそのまま改行する
	s2 := `1行目
2行目
3行目`
	fmt.Println(s2)
}
```

##### 実行結果

```text
1行目
2行目
3行目
---
1行目
2行目
3行目
```

##### ポイント

* 通常の1行の文字列に改行を少し入れたい場合は `\n` を使います。
* SQL文やJSON、複数行のメッセージなど、見た目の通りに記述したい場合はバッククォート `` ` `` が便利です。

### 1-3-3 論理値の基本を知ろう

Go言語で真偽値（正しい・間違い）を扱うための型が論理値型（`bool`型）です。

* **取りうる値**：`true`（真）または `false`（偽）の2つのみです。
* **ゼロ値**：初期値を指定せずに宣言した場合の初期値は `false` になります。
* **他の型との互換性**：他の言語（C言語など）のように `0` を `false`、`1` を `true` として扱うことはできません。

```go
package main

import "fmt"

func main() {
	var b1 bool = true // 型を明示して宣言
	b2 := false        // 型推論を使って宣言
	var b3 bool        // 初期値なし（ゼロ値は false）

	fmt.Println(b1, b2, b3) // true false false
}
```

---

#### 1. 論理演算子

複数の論理値（または条件式）を組み合わせて評価するために、論理演算子を使用します。

| 演算子 | 名称            | 説明                                         | 例                         |
| :----: | :-------------- | :------------------------------------------- | :------------------------- |
|  `&&`  | 論理積（AND）   | 両方が `true` のときだけ `true` になる       | `true && false` → `false`  |
| `\|\|` | 論理和（OR）    | どちらか一方が `true` であれば `true` になる | `true \|\| false` → `true` |
|  `!`   | 論理否定（NOT） | `true` と `false` を反転させる               | `!true` → `false`          |

##### サンプルコード

```go
package main

import "fmt"

func main() {
	fmt.Println("true && true =", true && true)
	fmt.Println("true && false =", true && false)
	fmt.Println("false && false =", false && false)

	fmt.Println("true || true =", true || true)
	fmt.Println("true || false =", true || false)
	fmt.Println("false || false =", false || false)

	fmt.Println("!true =", !true)
	fmt.Println("!false =", !false)
}
```

##### 実行結果

```text
true && true = true
true && false = false
false && false = false
true || true = true
true || false = true
false || false = false
!true = false
!false = true
```

##### ポイント

* **短絡評価（ショートサーキット）**
  * `A && B` では、`A` が `false` だった時点で結果が `false` に確定するため、`B` は評価されません。
  * `A || B` では、`A` が `true` だった時点で結果が `true` に確定するため、`B` は評価されません。
* **比較演算子との組み合わせ** 実際のプログラムでは、以下のように比較演算子（`==`, `!=`, `<`, `>` など）と組み合わせて `if` 文の条件などでよく使われます。

  ```go
  age := 20
  isAdult := age >= 18 && age < 65
  fmt.Println(isAdult) // true
  ```

### 1-3-4 データ型を変換してみよう

Go言語は静的型付け言語であり、異なるデータ型同士の**暗黙の型変換（自動変換）は行われません**。別の型として扱いたい場合は、明示的に変換（キャスト）する必要があります。

---

#### 1. 数値のcast

数値型同士（例：`int` と `float64`、`int` と `int64` など）を変換する場合は、`変換したい型(値)` の形式で記述します。

##### サンプルコード

```go
package main

import "fmt"

func main() {
	var i int = 42
	var f float64 = 3.9

	// int から float64 への変換
	iToF := float64(i)
	fmt.Printf("int -> float64: %v (%T)\n", iToF, iToF)

	// float64 から int への変換（小数点以下は切り捨て）
	fToI := int(f)
	fmt.Printf("float64 -> int: %v (%T)\n", fToI, fToI)

	// 異なる数値型同士の計算
	// sum := i + f // コンパイルエラー
	sum := float64(i) + f
	fmt.Printf("計算結果: %v (%T)\n", sum, sum)

	// int から int64 への変換（同じ整数でも型が異なれば変換が必要）
	var i64 int64 = int64(i)
	fmt.Printf("int -> int64: %v (%T)\n", i64, i64)
}
```

##### 実行結果

```text
int -> float64: 42 (float64)
float64 -> int: 3 (int)
計算結果: 45.9 (float64)
int -> int64: 42 (int64)
```

##### ポイント

* **小数点以下の切り捨て**：`float64` から `int` に変換すると、四捨五入ではなく小数点以下が**切り捨て**られます。
* **オーバーフローに注意**：大きな範囲を持つ型（例：`int64`）から小さな範囲の型（例：`int8`）へ変換する際、値が収まりきらないと意図しない数値（オーバーフロー）になるため注意が必要です。

---

#### 2. 文字列のcast

Go言語では、`string(数値)` とすると文字コード（Unicodeコードポイント）として扱われてしまうため、**数値と文字列を相互に変換する場合は標準パッケージの `strconv` を使うのが基本**です。

##### サンプルコード

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	// --- 数値から文字列への変換 ---
	num := 123
	str1 := strconv.Itoa(num) // int -> string
	fmt.Printf("int -> string: %q (%T)\n", str1, str1)

	// 【注意】string(num) は数値の文字化ではなく文字コード変換になる
	fmt.Println("string(65):", string(65)) // "A" になる

	// --- 文字列から数値への変換 ---
	strNum := "456"
	n, err := strconv.Atoi(strNum) // string -> int
	if err != nil {
		fmt.Println("変換エラー:", err)
	} else {
		fmt.Printf("string -> int: %d (%T)\n", n, n)
	}

	// --- 浮動小数点数（float64）と文字列の変換 ---
	fStr := "3.14"
	f, err := strconv.ParseFloat(fStr, 64)
	if err == nil {
		fmt.Printf("string -> float64: %v (%T)\n", f, f)
	}

	// float64 -> string（'f': 指数表記にしない, 2: 小数点以下2桁, 64: float64）
	fToStr := strconv.FormatFloat(3.14159, 'f', 2, 64)
	fmt.Printf("float64 -> string: %q (%T)\n", fToStr, fToStr)
}
```

##### 実行結果

```text
int -> string: "123" (string)
string(65): A
string -> int: 456 (int)
string -> float64: 3.14 (float64)
float64 -> string: "3.14" (string)
```

##### よく使う `strconv` 関数まとめ

| 変換の方向           | 関数                                  | 備考                              |
| :------------------- | :------------------------------------ | :-------------------------------- |
| `int` → `string`     | `strconv.Itoa(i)`                     | 最も手軽に使える                  |
| `string` → `int`     | `strconv.Atoi(s)`                     | 戻り値は `(int, error)` の2つ     |
| `string` → `float64` | `strconv.ParseFloat(s, 64)`           | 戻り値は `(float64, error)` の2つ |
| `float64` → `string` | `strconv.FormatFloat(f, 'f', -1, 64)` | 桁数などのフォーマット指定が可能  |

##### ポイント

* **エラーハンドリング**：文字列を数値に変換する際、`"abc"` のように変換できない文字列が渡される可能性があるため、`strconv.Atoi` などは戻り値として `error` も返します。必ず `err != nil` のチェックを行う習慣をつけましょう。


## 1-4 データの構造のしくみを学ぼう
- Goには配列(Array)とスライス(Slice)と言うデータ構造がある。
  - 配列は固定長
  - スライスは可変長

### 1-4-1 配列(Array)基本を学ぼう

配列（Array）は、**同じデータ型の要素を固定の長さで並べて管理する**ためのデータ構造です。Go言語の配列は、一度作成すると**長さ（要素数）を変更できない**という特徴があります。

---

#### 1. 配列の宣言と初期化

配列は `[要素数]データ型` の形式で宣言します。

```go
package main

import "fmt"

func main() {
	// 1. 宣言のみ（すべての要素がゼロ値で初期化される）
	var a [3]int
	fmt.Println("a:", a) // [0 0 0]

	// 2. 要素を指定して初期化
	var b [3]int = [3]int{10, 20, 30}
	fmt.Println("b:", b) // [10 20 30]

	// 3. 短縮変数宣言（関数内のみ）
	c := [3]string{"Apple", "Banana", "Cherry"}
	fmt.Println("c:", c) // [Apple Banana Cherry]

	// 4. [...] で要素数を自動推論する
	d := [...]int{1, 2, 3, 4}
	fmt.Println("d:", d) // [1 2 3 4]
}
```

---

#### 2. 要素の取得と変更

配列の要素には、0から始まるインデックス `[i]` を指定してアクセスします。

```go
package main

import "fmt"

func main() {
	fruits := [3]string{"Apple", "Banana", "Cherry"}

	// 要素の取得
	fmt.Println("1番目:", fruits[0]) // Apple
	fmt.Println("2番目:", fruits[1]) // Banana

	// 要素の変更
	fruits[1] = "Orange"
	fmt.Println("変更後:", fruits) // [Apple Orange Cherry]

	// 配列の長さ（要素数）を取得
	fmt.Println("長さ:", len(fruits)) // 3
}
```

---

#### 3. 配列の繰り返し処理（for / range）

配列のすべての要素を順番に処理する場合は、`for` ループと `range` を使うのが一般的です。

```go
package main

import "fmt"

func main() {
	nums := [3]int{10, 20, 30}

	// インデックスと値の両方を取得
	for i, v := range nums {
		fmt.Printf("インデックス %d: 値 %d\n", i, v)
	}

	// 値だけが必要な場合はインデックスをブランク識別子 _ にする
	for _, v := range nums {
		fmt.Println("値のみ:", v)
	}
}
```

##### 実行結果

```text
インデックス 0: 値 10
インデックス 1: 値 20
インデックス 2: 値 30
値のみ: 10
値のみ: 20
値のみ: 30
```

---

#### 4. 押さえておきたいポイント

* **長さも型の一部** `[3]int` と `[4]int` は異なる型として扱われるため、互いに代入したり比較したりすることはできません。
* **値型（コピー渡し）である** Go言語の配列は値型です。別の変数に代入したり、関数に引数として渡したりすると、**配列全体がコピー**されます。コピー先の要素を変更しても、元の配列には影響しません。
* **実務での使い分け** 長さが固定されている配列よりも、要素数を柔軟に追加・変更できる\*\*スライス（Slice）\*\*の方がGo言語ではよく使われます。配列はスライスの土台（裏側のメモリ構造）として理解しておくと役立ちます。

### 1-4-2 スライス(Slice)の基本を学ぼう

スライス（Slice）は、**同じデータ型の要素を可変長（長さを自由に変更できる状態）で管理する**ためのデータ構造です。Go言語の実務では、長さが固定されている配列（Array）よりも、このスライスが圧倒的によく使われます。

---

#### 1. スライスの宣言と初期化

スライスは、要素数を指定せずに `[]データ型` の形式で宣言します。

```go
package main

import "fmt"

func main() {
	// 1. 宣言のみ（ゼロ値は nil）
	var s1 []int
	fmt.Println("s1:", s1, "is nil?", s1 == nil) // [] is nil? true

	// 2. 要素を指定して初期化（スライスリテラル）
	s2 := []int{10, 20, 30}
	fmt.Println("s2:", s2) // [10 20 30]

	// 3. make関数で長さと容量（キャパシティ）を指定して作成
	// make([]型, 長さ, 容量) ※容量は省略可能
	s3 := make([]int, 3, 5)
	fmt.Printf("s3: %v, len=%d, cap=%d\n", s3, len(s3), cap(s3)) // [0 0 0], len=3, cap=5
}
```

---

#### 2. 要素の追加（append）と切り出し（スライシング）

スライスの便利な機能として、要素を末尾に追加する `append` 関数と、一部を切り出すスライシングがあります。

```go
package main

import "fmt"

func main() {
	fruits := []string{"Apple", "Banana"}

	// 要素の追加（戻り値を元の変数に代入するのが基本）
	fruits = append(fruits, "Cherry")
	fruits = append(fruits, "Orange", "Grape") // 複数同時に追加可能
	fmt.Println("追加後:", fruits) // [Apple Banana Cherry Orange Grape]

	// 一部の切り出し: スライス[開始位置:終了位置] ※終了位置の要素は含まれない
	sub := fruits[1:4]
	fmt.Println("切り出し(1:4):", sub) // [Banana Cherry Orange]

	// 開始位置や終了位置は省略可能
	fmt.Println("先頭から3つ:", fruits[:3]) // [Apple Banana Cherry]
	fmt.Println("2番目以降:", fruits[2:])  // [Cherry Orange Grape]
}
```

---

#### 3. 長さ（len）と容量（cap）

スライスには「現在の要素数」である\*\*長さ（`len`）**と、「メモリを再確保せずに追加できる上限」である**容量（`cap`）\*\*という2つの概念があります。

```go
package main

import "fmt"

func main() {
	s := make([]int, 2, 3)
	fmt.Printf("初期状態: %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	s = append(s, 10)
	fmt.Printf("1つ追加 : %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	// 容量を超えると、裏側で新しい配列が確保され容量が自動で拡張される
	s = append(s, 20)
	fmt.Printf("さらに追加: %v (len=%d, cap=%d)\n", s, len(s), cap(s))
}
```

##### 実行結果

```text
初期状態: [0 0] (len=2, cap=3)
1つ追加 : [0 0 10] (len=3, cap=3)
さらに追加: [0 0 10 20] (len=4, cap=6)
```

---

#### 4. 押さえておきたいポイント

* **参照型（裏側の配列を共有する）** スライスは裏側にある配列への「参照（ポインタ）」を持っています。別の変数に代入したりスライシングしたりした際、**要素を変更すると元のスライスにも影響する**点に注意が必要です。

  ```go
  a := []int{1, 2, 3}
  b := a
  b[0] = 99
  fmt.Println(a) // [99 2 3] ← a の値も変わる
  ```
* **完全に独立したコピーを作るには `copy` を使う** 元のスライスに影響を与えずに複製したい場合は、組み込みの `copy` 関数を使います。

  ```go
  src := []int{1, 2, 3}
  dst := make([]int, len(src))
  copy(dst, src)
  dst[0] = 99
  fmt.Println("src:", src, "dst:", dst) // src: [1 2 3] dst: [99 2 3]
  ```
* **配列との使い分け** サイズが厳密に決まっている場合や定数的に扱いたい場合は「配列」、それ以外のほとんどのケースでは柔軟に扱える「スライス」を使います。

### 1-4-3 バイト配列をしろう

バイト配列（一般的にはバイトスライス `[]byte`）は、**データを1バイト（8ビット：0〜255の整数）単位の並びとして扱う**ためのデータ構造です。Go言語では `byte` は `uint8` のエイリアス（別名）として定義されています。

ファイルの読み書き、ネットワーク通信、JSONデータのやり取りなど、Go言語の実務では非常に頻繁に使われます。

---

#### 1. バイト配列の宣言と初期化

バイト配列は `[]byte` 型として宣言します。文字列（`string`）から簡単に変換して作成することもできます。

```go
package main

import "fmt"

func main() {
	// 1. リテラルで直接初期化（0〜255の数値、またはシングルクォートの文字）
	b1 := []byte{72, 101, 108, 108, 111}
	b2 := []byte{'H', 'e', 'l', 'l', 'o'}
	fmt.Println("b1:", b1) // [72 101 108 108 111]
	fmt.Println("b2:", b2) // [72 101 108 108 111]

	// 2. 文字列から []byte へ変換（最もよく使う方法）
	b3 := []byte("Hello")
	fmt.Println("b3:", b3) // [72 101 108 108 111]

	// 3. make関数で長さを指定して作成（ゼロ値は 0）
	b4 := make([]byte, 4)
	fmt.Println("b4:", b4) // [0 0 0 0]
}
```

---

#### 2. 文字列（`string`）との相互変換

Go言語の文字列（`string`）は中身がUTF-8のバイト列であるため、`[]byte` と `string` は互いに変換できます。

```go
package main

import "fmt"

func main() {
	// string -> []byte
	str := "Hello, Go!"
	bytes := []byte(str)
	fmt.Printf("bytes: %v (長さ: %d)\n", bytes, len(bytes))

	// []byte -> string
	restored := string(bytes)
	fmt.Println("restored:", restored) // Hello, Go!

	// 日本語（マルチバイト文字）の場合
	ja := "あいう"
	jaBytes := []byte(ja)
	fmt.Printf("日本語のバイト列: %v (バイト数: %d)\n", jaBytes, len(jaBytes)) // 1文字3バイト×3 = 9バイト
	fmt.Println("復元:", string(jaBytes))
}
```

##### 実行結果

```text
bytes: [72 101 108 108 111 44 32 71 111 33] (長さ: 10)
restored: Hello, Go!
日本語のバイト列: [227 129 130 227 129 132 227 129 134] (バイト数: 9)
復元: あいう
```

---

#### 3. バイト配列の操作（`bytes` パッケージ）

文字列を操作するときに `strings` パッケージを使うように、バイト配列を操作するときは標準ライブラリの `bytes` パッケージを使います。

```go
package main

import (
	"bytes"
	"fmt"
)

func main() {
	b1 := []byte("apple")
	b2 := []byte("apple")
	b3 := []byte("banana")

	// 比較（Equal）
	fmt.Println("b1 == b2?", bytes.Equal(b1, b2)) // true
	fmt.Println("b1 == b3?", bytes.Equal(b1, b3)) // false

	// 置換（ReplaceAll）
	msg := []byte("Hello World")
	replaced := bytes.ReplaceAll(msg, []byte("World"), []byte("Go"))
	fmt.Println("置換後:", string(replaced)) // Hello Go

	// 結合（Join）
	parts := [][]byte{[]byte("Go"), []byte("lang")}
	joined := bytes.Join(parts, []byte("-"))
	fmt.Println("結合後:", string(joined)) // Go-lang
}
```

---

#### 4. 押さえておきたいポイント

* **`string` との大きな違い（可変か不変か）**
  * `string` は\*\*イミュータブル（不変）\*\*なため、1文字だけ書き換えることはできません。
  * `[]byte` は\*\*ミュータブル（可変）\*\*なため、`b[0] = 'h'` のように要素を直接書き換えることができます。
* **日本語の長さ（`len`）に注意** UTF-8では、半角英数字は1バイトですが、日本語（ひらがな・漢字など）は1文字あたり3バイト（絵文字などは4バイト）になります。そのため、`len([]byte("あ"))` は `1` ではなく `3` を返します。
* **入出力（I/O）の基本型** ファイル読み込み（`os.ReadFile`）やHTTPレスポンスの本文（`io.ReadAll`）など、外部とデータをやり取りする際の標準的な形式として `[]byte` が使われます。

#### 1-4-4 マップ(Map)の基本を学ぼう

マップ（Map）は、**「キー（Key）」と「値（Value）」のペアでデータを管理する**ためのデータ構造です。他の言語では「辞書（Dictionary）」や「連想配列」「ハッシュ」と呼ばれることもあります。

キーを指定することで、対応する値に高速にアクセスできるのが特徴です。

---

#### 1. マップの宣言と初期化

マップは `map[キーの型]値の型` の形式で宣言します。

```go
package main

import "fmt"

func main() {
	// 1. 宣言のみ（ゼロ値は nil）
	// ※ nil のマップには値を追加できないため注意
	var m1 map[string]int
	fmt.Println("m1:", m1, "is nil?", m1 == nil) // map[] is nil? true

	// 2. make関数で初期化して作成（空のマップ）
	m2 := make(map[string]int)
	m2["apple"] = 100
	fmt.Println("m2:", m2) // map[apple:100]

	// 3. マップリテラルで初期値を指定して作成
	m3 := map[string]int{
		"apple":  100,
		"banana": 200,
		"cherry": 300, // 最後の行にもカンマが必要
	}
	fmt.Println("m3:", m3) // map[apple:100 banana:200 cherry:300]
}
```

---

#### 2. 要素の追加・更新・取得・削除

マップの要素には、キー `[key]` を指定してアクセスします。

```go
package main

import "fmt"

func main() {
	prices := map[string]int{
		"apple":  100,
		"banana": 200,
	}

	// 追加（存在しないキーを指定）
	prices["orange"] = 150

	// 更新（既存のキーを指定）
	prices["apple"] = 120

	// 取得
	fmt.Println("appleの価格:", prices["apple"]) // 120

	// 存在確認付きの取得（カンマ・OKイディオム）
	val, ok := prices["grape"]
	if ok {
		fmt.Println("grapeの価格:", val)
	} else {
		fmt.Println("grapeは存在しません（取得値:", val, "）") // 0 が返る
	}

	// 削除（組み込みの delete 関数）
	delete(prices, "banana")
	fmt.Println("削除後:", prices) // map[apple:120 orange:150]

	// 要素数の取得
	fmt.Println("要素数:", len(prices)) // 2
}
```

---

#### 3. マップの繰り返し処理（for / range）

マップの全要素を順番に処理する場合は、`for` ループと `range` を使います。

```go
package main

import "fmt"

func main() {
	scores := map[string]int{
		"Alice": 85,
		"Bob":   92,
		"Carol": 78,
	}

	// キーと値の両方を取得
	for name, score := range scores {
		fmt.Printf("%s: %d点\n", name, score)
	}

	// キーだけが必要な場合
	for name := range scores {
		fmt.Println("名前:", name)
	}
}
```

##### 実行結果（例）

```text
Alice: 85点
Bob: 92点
Carol: 78点
名前: Alice
名前: Bob
名前: Carol
```

---

#### 4. 押さえておきたいポイント

* **キーの存在確認には 2つ目の戻り値 `ok` を使う** 存在しないキーにアクセスしてもエラーにはならず、値の型の**ゼロ値**（`int` なら `0`、`string` なら `""`）が返ります。「値が本当に `0` なのか」「キーが存在しないのか」を区別するには、必ず `v, ok := m[key]` の形式で確認します。
* **反復処理の順序は保証されない** `for range` でマップをループする際、取り出される順序は毎回ランダムになります。特定の順序で処理したい場合は、キーをスライスに集めてソートしてからアクセスします。
* **参照型である** スライスと同様にマップも参照型です。別の変数に代入したり関数に渡したりした際、要素を変更すると元のマップにも反映されます。
* **`nil` マップへの書き込みは panic** `var m map[string]int` のように宣言しただけの状態（`nil`）で `m["key"] = 1` と書き込むと、実行時エラー（panic）になります。必ず `make` かリテラルで初期化してから使います。

## 1-5 関数で処理をまとめよう
- 関数とはひとまとまりの処理に名前をつけ何度も呼び出せるようにしたもの。
- 独自の関数を定義することができる

### 1-5-1 関数の基本をしろう

関数（Function）は、**特定の処理をひとつにまとめて名前を付け、再利用できるようにしたもの**です。Go言語では `func` キーワードを使って関数を定義します。

---

#### 1. 関数の定義と呼び出し

基本的な構文は `func 関数名(引数名 型) 戻り値の型 { 処理 }` です。

```go
package main

import "fmt"

// 引数なし・戻り値なし
func sayHello() {
	fmt.Println("Hello, Go!")
}

// 引数あり・戻り値あり
func add(a int, b int) int {
	return a + b
}

// 同じ型の引数が続く場合は、型をまとめて記述できる
func multiply(a, b int) int {
	return a * b
}

func main() {
	sayHello()

	sum := add(3, 5)
	fmt.Println("3 + 5 =", sum) // 8

	prod := multiply(4, 6)
	fmt.Println("4 * 6 =", prod) // 24
}
```

---

#### 2. 複数の戻り値

Go言語の関数は、**複数の値を同時に返す**ことができます。実務では「処理結果とエラー（`error`）」の2つを返すパターンが非常に頻繁に使われます。

```go
package main

import "fmt"

// 商と余りの2つを返す関数
func divide(a, b int) (int, int) {
	q := a / b
	r := a % b
	return q, r
}

func main() {
	// 2つの戻り値をそれぞれ受け取る
	q, r := divide(10, 3)
	fmt.Printf("商: %d, 余り: %d\n", q, r) // 商: 3, 余り: 1

	// 使わない戻り値はブランク識別子 _ で受け取って破棄する
	onlyQ, _ := divide(10, 3)
	fmt.Println("商のみ:", onlyQ) // 3
}
```

---

#### 3. 名前付き戻り値（Named Return Values）

戻り値に名前を付けておくことで、`return` だけでその変数の値を返すこと（裸の return / Naked Return）ができます。

```go
package main

import "fmt"

// 戻り値に名前 (area, perimeter) と型を指定
func rectMetrics(width, height int) (area int, perimeter int) {
	area = width * height
	perimeter = 2 * (width + height)
	return // area と perimeter がそのまま返される
}

func main() {
	a, p := rectMetrics(5, 3)
	fmt.Printf("面積: %d, 周囲長: %d\n", a, p) // 面積: 15, 周囲長: 16
}
```

---

#### 4. 可変長引数（Variadic Functions）

引数の数が決まっていない場合は、型の前に `...` を付けることで可変長引数として受け取れます。関数内ではスライスとして扱われます。

```go
package main

import "fmt"

// 任意の数の int を受け取って合計する
func sumAll(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	fmt.Println(sumAll(1, 2, 3))       // 6
	fmt.Println(sumAll(10, 20, 30, 40)) // 100

	// スライスを展開して渡す場合は後ろに ... を付ける
	slice := []int{5, 10, 15}
	fmt.Println(sumAll(slice...)) // 30
}
```

---

#### 5. 押さえておきたいポイント

* **可視性（スコープ）は先頭の1文字で決まる**
  * 大文字で始まる関数名（例：`Add`）：他のパッケージからも呼び出せる（公開 / Exported）。
  * 小文字で始まる関数名（例：`add`）：同じパッケージ内からのみ呼び出せる（非公開 / Unexported）。
* **オーバーロード（多重定義）はない** 他の言語のように「同じ関数名で引数の型や数だけが異なる関数」を定義することはできません。
* **値渡しが基本** 引数として渡された値は原則コピーされます。関数内で元の変数を直接書き換えたい場合はポインタ（`*型`）を使用します（スライスやマップは参照型のためそのまま変更が反映されます）。


### 1-5-2 クロージャーのしくみを学ぼう

クロージャー（Closure：関数閉包）とは、\*\*「関数と、その関数が作られたときの周囲の環境（変数）をセットで保持するしくみ」\*\*のことです。

Go言語では関数を値として変数に代入したり、関数の戻り値として返したりできるため、クロージャーを自然に記述できます。

---

#### 1. 無名関数と関数リテラル

クロージャーを理解するための前提として、まずは名前のない関数（無名関数）を変数に代入したり、その場で実行したりする書き方を確認します。

```go
package main

import "fmt"

func main() {
	// 無名関数を変数に代入
	greet := func(name string) {
		fmt.Printf("Hello, %s!\n", name)
	}
	greet("Go") // Hello, Go!

	// 定義と同時に即座に実行する
	func(a, b int) {
		fmt.Println("合計:", a+b) // 合計: 7
	}(3, 4)
}
```

---

#### 2. クロージャーの基本例（カウンター）

クロージャーの最もわかりやすい例が「呼び出すたびに値が1増えるカウンター」です。通常、関数内のローカル変数は関数が終了すると消えますが、**返された無名関数から参照されている変数はメモリに保持され続けます**。

```go
package main

import "fmt"

// int を返す「関数」を返す関数
func makeCounter() func() int {
	count := 0 // この変数がクロージャーに閉じ込められる（キャプチャされる）

	return func() int {
		count++
		return count
	}
}

func main() {
	c1 := makeCounter()
	fmt.Println("c1:", c1()) // 1
	fmt.Println("c1:", c1()) // 2
	fmt.Println("c1:", c1()) // 3

	// 新しく作ると、別の独立した count を持つ
	c2 := makeCounter()
	fmt.Println("c2:", c2()) // 1
	fmt.Println("c1:", c1()) // 4（c2の影響は受けない）
}
```

##### 実行結果

```text
c1: 1
c1: 2
c1: 3
c2: 1
c1: 4
```

---

#### 3. 実用的なパターン（設定を閉じ込める）

特定の係数やプレフィックスなどをあらかじめ「閉じ込めた」専用の関数を作るのにも便利です。

```go
package main

import "fmt"

// 指定した値を足し込む関数を生成する
func makeAdder(base int) func(int) int {
	return func(x int) int {
		return base + x
	}
}

func main() {
	add10 := makeAdder(10)
	add100 := makeAdder(100)

	fmt.Println(add10(5))   // 15
	fmt.Println(add100(5))  // 105
}
```

---

#### 4. 押さえておきたいポイント

* **変数は「値」ではなく「参照（変数そのもの）」をキャプチャする** クロージャーは作成時の値のコピーではなく、外側の変数そのものを参照します。そのため、クロージャー内で変数を書き換えると、その変更が保持され続けます。
* **状態を持たせられる** 構造体（struct）を使わなくても、クロージャーを使えば「外部から直接書き換えられないプライベートな状態」を持つ関数を手軽に作れます。
* **よくある使いどころ**
  * コールバック関数やミドルウェアの作成（HTTPハンドラのラップなど）
  * 連番やIDを生成するジェネレーター
  * `defer` 文と組み合わせて処理の終了時に値を参照するケース

### 1-5-3 可変引数を使ってみよう

可変引数（可変長引数 / Variadic Parameters）は、**関数に渡す引数の数が決まっていない（0個以上いくつでも渡せる）場合に使うしくみ**です。

代表例として、普段よく使う `fmt.Println(a ...any)` も可変引数を使って実装されています。

---

#### 1. 基本的な書き方と呼び出し

引数の型の前に `...` を付けるだけで可変引数になります。**関数の中では、その型のスライス（`[]型`）として扱われます。**

```go
package main

import "fmt"

// int型の値をいくつでも受け取れる関数
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	// 引数は 0 個でもOK
	fmt.Println("0個:", sum())               // 0
	fmt.Println("2個:", sum(10, 20))         // 30
	fmt.Println("5個:", sum(1, 2, 3, 4, 5))  // 15
}
```

---

#### 2. 通常の引数と組み合わせる

通常の引数と可変引数を組み合わせることもできます。ただし、**可変引数は必ず引数リストの一番最後**に配置する必要があります。

```go
package main

import "fmt"

// prefix は通常の引数、names が可変引数（最後に置く）
func greetAll(prefix string, names ...string) {
	for _, name := range names {
		fmt.Printf("%s, %s!\n", prefix, name)
	}
}

func main() {
	greetAll("Hello", "Alice", "Bob", "Carol")
}
```

##### 実行結果

```text
Hello, Alice!
Hello, Bob!
Hello, Carol!
```

---

#### 3. スライスを可変引数として展開して渡す

すでにスライスとして持っている値を可変引数の関数に渡したい場合は、**変数名の後ろに `...` を付けて展開**します。

```go
package main

import "fmt"

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	scores := []int{80, 90, 75, 100}

	// スライスの後ろに ... を付けて渡す
	total := sum(scores...)
	fmt.Println("合計点:", total) // 345
}
```

---

#### 4. 押さえておきたいポイント

* **関数内ではスライスとして扱われる** `nums ...int` は関数内では `[]int` とまったく同じように `len(nums)` や `for range` で操作できます。
* **可変引数は1つの関数につき1つまで（末尾のみ）** `func example(a ...int, b string)` のように途中に置いたり、`func example(a ...int, b ...string)` のように複数指定したりするとコンパイルエラーになります。
* **引数が0個のときは `nil` スライスになる** `sum()` のように何も渡さずに呼び出した場合、関数内の `nums` は `nil`（長さ0のスライス）になります。`for range` は `nil` スライスでもエラーなく0回ループして終了します。
* **`any`（`interface{}`）と組み合わせる** `func printAll(values ...any)` のようにすれば、型を問わずにさまざまな値をまとめて受け取る関数も作れます（`fmt.Println` と同じ仕組みです）。