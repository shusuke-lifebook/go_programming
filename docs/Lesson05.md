# Lesson 5 ゴルーチン
- Goの並行処理で重要なゴルーチンについて基本的な使い方や例を説明しつつ、並行処理のプログラムについて学んでいこう。

## 5-1 並行処理を作ろう

Go言語の最大の強みの1つが、**並行処理（複数の処理を同時に進めること）を非常に簡単かつ軽量に書ける**点です。他の言語でスレッドを立てるよりもずっと少ないメモリコストで、数千〜数万の並行処理を同時に動かせます。

---

### 5-1-1 goroutine(ゴルーチン)で並行処理を実行しよう

Go言語で並行処理を実行するには、関数呼び出しの前に **`go`** キーワードを付けるだけです。これにより、その関数は\*\*goroutine（ゴルーチン）\*\*という軽量な実行単位としてバックグラウンドで並行実行されます。

#### サンプルコード

```go
package main

import (
	"fmt"
	"time"
)

func say(msg string) {
	for i := 1; i <= 3; i++ {
		fmt.Printf("%s: %d\n", msg, i)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	// go を付けて呼び出すと、並行で実行される
	go say("goroutine")

	// 通常の関数呼び出し（main の処理として実行される）
	say("main")
}
```

#### 実行結果（例）

```text
main: 1
goroutine: 1
goroutine: 2
main: 2
main: 3
goroutine: 3
```

※ 実行タイミングによって出力の順番は毎回変わります。

#### ポイント

* **`main` 関数が終わると、すべての goroutine も強制終了する** Go言語では、`main` 関数（メインの goroutine）が終了すると、他に実行中の goroutine があっても完了を待たずにプログラム全体が終了してしまいます。 上記の例では `main` 側にも `say("main")` の待機時間があったため両方実行されましたが、`go say("goroutine")` のみで `main` がすぐ終わる場合、何も出力されずに終了してしまいます。

---

### 5-1-2 sync.WaitGroupで並行処理を待機させよう

`time.Sleep` で待つのではなく、\*\*「起動した goroutine がすべて終わるまで確実に待機する」\*\*ために使うのが、標準ライブラリ `sync` パッケージの **`sync.WaitGroup`** です。

#### `WaitGroup` の3つのメソッド

| メソッド | 役割 |
| :--- | :--- |
| `wg.Add(n)` | 待機する goroutine の数をカウンタに `+n` する |
| `wg.Done()` | 処理が1つ完了したことを通知する（カウンタを `-1` する） |
| `wg.Wait()` | カウンタが `0` になるまで、その場で処理をブロックして待機する |

#### サンプルコード

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

// WaitGroup は必ずポインタ (*sync.WaitGroup) で渡す
func worker(id int, wg *sync.WaitGroup) {
	// 関数終了時に確実に Done() を呼ぶ（defer の活用）
	defer wg.Done()

	fmt.Printf("Worker %d: 処理開始\n", id)
	time.Sleep(500 * time.Millisecond)
	fmt.Printf("Worker %d: 処理完了\n", id)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		// 1. goroutine を起動する前に必ず Add(1) を呼ぶ
		wg.Add(1)
		go worker(i, &wg)
	}

	fmt.Println("すべての Worker の完了を待機中...")
	// 2. カウンタが 0 になるまで待つ
	wg.Wait()
	fmt.Println("すべての Worker が完了しました！")
}
```

#### 実行結果（例）

```text
すべての Worker の完了を待機中...
Worker 3: 処理開始
Worker 1: 処理開始
Worker 2: 処理開始
Worker 2: 処理完了
Worker 1: 処理完了
Worker 3: 処理完了
すべての Worker が完了しました！
```

#### ポイント

* **`wg.Add(1)` は `go` の前に書く** goroutine の中で `wg.Add(1)` を呼ぶと、実行される前に `wg.Wait()` が通過してしまい、待機できなくなる可能性があります。
* **関数に渡すときはポインタ（`*sync.WaitGroup`）を使う** 値渡しにしてしまうと `WaitGroup` がコピーされてしまい、元の `wg` のカウンタが減らずに永遠に待機し続ける（デッドロックする）ため注意しましょう。
* **`defer wg.Done()` が鉄則** 処理の途中でエラーや `return` が起きても確実にカウンタを減らすため、関数の先頭で `defer wg.Done()` と書いておくのが基本です。

## 5-2 チャネルでゴルーチンと値のやりとりをしよう

チャネル（`channel`）は、\*\*ゴルーチン（goroutine）同士で安全にデータをやり取りするためのパイプ（通り道）\*\*です。

Go言語には、> 「メモリを共有して通信するな。通信することでメモリを共有せよ」\
という有名な格言があり、並行処理でのデータ受け渡しにはこのチャネルを使うのが基本です。

---

### 5-2-1 チャネルを使って値をやりとりしよう

チャネルは `make(chan 型)` で作成し、矢印演算子 **`<-`** を使って値を送信・受信します。

| 操作 | 書き方 | 意味 |
| :--- | :--- | :--- |
| **作成** | `ch := make(chan string)` | `string` 型をやり取りするチャネルを作成 |
| **送信** | `ch <- "hello"` | チャネル `ch` に値を送る |
| **受信** | `msg := <-ch` | チャネル `ch` から値を受け取る |

#### サンプルコード（バッファなしチャネル）

```go
package main

import "fmt"

func main() {
	// string 型のチャネルを作成
	ch := make(chan string)

	// ゴルーチンを起動してチャネルに値を送信する
	go func() {
		ch <- "こんにちは、チャネル！"
	}()

	// チャネルから値を受信する（送信されるまでここで待機する）
	msg := <-ch
	fmt.Println("受信したメッセージ:", msg)
}
```

#### 実行結果

```text
受信したメッセージ: こんにちは、チャネル！
```

#### ポイント

* **送受信が揃うまでブロック（待機）する** バッファなしチャネルでは、送信側（`ch <- v`）は受信側が受け取るまで待機し、受信側（`<-ch`）は送信側が値を送るまで待機します。そのため、この仕組みだけでゴルーチン間の同期をとることができます。
* **デッドロックに注意** 同じゴルーチン内で、受信する相手がいないのにバッファなしチャネルへ送信したりすると、永遠に待ち続けて `fatal error: all goroutines are asleep - deadlock!` が発生します。

---

### 5-2-2 バッファありチャネルを使って値をやりとりしよう

`make(chan 型, バッファサイズ)` のように第2引数にサイズを指定すると、\*\*指定した個数まで値を溜めておける「バッファありチャネル」\*\*を作成できます。

#### サンプルコード

```go
package main

import "fmt"

func main() {
	// 最大2つまで値を溜めておけるチャネルを作成
	ch := make(chan int, 2)

	// 受信側がまだいなくても、バッファに空きがあればブロックせず送信できる
	ch <- 10
	ch <- 20
	// ch <- 30 // 3つ目を送ろうとするとバッファが満杯のためブロック（デッドロック）する

	fmt.Println("現在の要素数:", len(ch), "容量:", cap(ch))

	// 送った順番（FIFO：先入れ先出し）に取り出される
	fmt.Println(<-ch) // 10
	fmt.Println(<-ch) // 20
}
```

#### 実行結果

```text
現在の要素数: 2 容量: 2
10
20
```

#### ポイント

* **ブロックするタイミングの違い**
  * **送信側**：バッファが**満杯**のときだけブロックします。
  * **受信側**：バッファが**空**のときだけブロックします。
* **`len(ch)` と `cap(ch)`** スライスと同様に、`len(ch)` で現在溜まっている要素数、`cap(ch)` でバッファの最大容量を確認できます。

---

### 5-2-3 rangeとcloseでチャネルから値を取り出そう

チャネルに複数のデータを連続で送り、受信側ですべて取り出したい場合は、**送信側が `close(ch)` でチャネルを閉じ、受信側が `for v := range ch` でループ処理する**のが定番パターンです。

#### サンプルコード

```go
package main

import "fmt"

func sendNumbers(ch chan int) {
	for i := 1; i <= 5; i++ {
		ch <- i * 10
	}
	// すべてのデータを送り終わったらチャネルを閉じる
	close(ch)
}

func main() {
	ch := make(chan int)

	go sendNumbers(ch)

	// チャネルが close されるまで繰り返し値を受信する
	for v := range ch {
		fmt.Println("受信:", v)
	}

	fmt.Println("すべての値を受信しました")
}
```

#### 実行結果

```text
受信: 10
受信: 20
受信: 30
受信: 40
受信: 50
すべての値を受信しました
```

#### ポイント

* **`close(ch)` は送信側が行う** すでに閉じられたチャネルに再び値を送信すると **`panic`** が発生します。そのため、原則として「データを送る側」が送り終えたタイミングで `close(ch)` を呼びます。
* **閉じ忘れるとデッドロックする** `for v := range ch` はチャネルが `close` されるまで永遠に待ち続けるため、送信側で `close(ch)` を忘れるとデッドロックになります。
* **閉じたチャネルからの受信** チャネルが閉じられたかどうかを個別に確認したい場合は、`v, ok := <-ch` と書くことができます。閉じられていて中身も空であれば、`ok` は `false` になります。

## 5-3 2つのゴルーチンで値を送受信しよう

並行処理の代表的な設計パターンのひとつに、**Producer（生産者）** と **Consumer（消費者）** があります。データを生成するゴルーチンと、それを処理するゴルーチンを役割分担し、チャネルでつなぐことで、見通しが良く安全な並行処理を実現できます。

---

### 5-3-1 ProducerとConsumerのゴルーチンを作ろう

ここでは、次の2つの役割に分けてプログラムを組み立てます。

* **Producer（生産者）**：データを作成し、チャネルへ送信する。すべての送信が終わったら `close(ch)` を呼ぶ。
* **Consumer（消費者）**：チャネルからデータを受信し、順次処理を行う。処理が終わったら `wg.Done()` で完了を通知する。

さらに、関数の引数で\*\*チャネルの方向（送信専用 `chan<- T` / 受信専用 `<-chan T`）\*\*を指定しておくと、誤った操作をコンパイル時に防げるためより安全になります。

#### サンプルコード

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

// Producer（生産者）：送信専用チャネル (chan<- int) にデータを送る
func producer(ch chan<- int) {
	for i := 1; i <= 5; i++ {
		fmt.Printf("[Producer] %d を作成・送信しました\n", i)
		ch <- i
		time.Sleep(100 * time.Millisecond)
	}
	// すべてのデータを送り終えたら必ずチャネルを閉じる
	close(ch)
	fmt.Println("[Producer] 送信完了（チャネルをクローズ）")
}

// Consumer（消費者）：受信専用チャネル (<-chan int) からデータを受け取って処理する
func consumer(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	// チャネルが close されるまで繰り返し受信する
	for v := range ch {
		fmt.Printf("  [Consumer] %d を受信・処理中...\n", v)
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Println("  [Consumer] すべての処理が完了しました")
}

func main() {
	// バッファ付きチャネル（送信側が少し先行できるようにしている）
	ch := make(chan int, 2)
	var wg sync.WaitGroup

	// Producer ゴルーチンを起動
	go producer(ch)

	// Consumer ゴルーチンを起動（完了を WaitGroup で待機）
	wg.Add(1)
	go consumer(ch, &wg)

	// Consumer の処理がすべて終わるまで main を待機させる
	wg.Wait()
	fmt.Println("すべての処理が正常に終了しました")
}
```

#### 実行結果（例）

```text
[Producer] 1 を作成・送信しました
  [Consumer] 1 を受信・処理中...
[Producer] 2 を作成・送信しました
  [Consumer] 2 を受信・処理中...
[Producer] 3 を作成・送信しました
[Producer] 4 を作成・送信しました
  [Consumer] 3 を受信・処理中...
[Producer] 5 を作成・送信しました
[Producer] 送信完了（チャネルをクローズ）
  [Consumer] 4 を受信・処理中...
  [Consumer] 5 を受信・処理中...
  [Consumer] すべての処理が完了しました
すべての処理が正常に終了しました
```

#### ポイント

* **チャネルの方向指定（単方向チャネル）**
  * `chan<- int`：送信専用（関数内で受信や誤った操作ができない）
  * `<-chan int`：受信専用（関数内で送信や `close` ができない） このように制約を付けることで、「誰が送信して誰が受信するか」がコードから一目で分かるようになります。
* **バッファサイズによる速度差の吸収** 上記の例では Producer（100ms間隔）より Consumer（200ms間隔）の処理が少し遅いため、`make(chan int, 2)` とバッファを持たせることで、一時的な処理速度の差を吸収できます。
* **応用しやすい構造** 今回は Consumer を1つにしていますが、同じ `consumer` 関数を複数ゴルーチンで起動すれば、そのまま「複数のワーカーで並列処理する（ワーカープール）」構成に拡張できます。


## 5-4 pipelineによる並行処理

パイプライン（pipeline）とは、**複数のステージ（処理段階）をチャネルで直列につなぎ、工場のベルトコンベアのようにデータを次々と流しながら並行処理するパターン**です。

各ステージは「受信専用チャネルから値を受け取り、加工して、送信専用チャネルへ流す」というシンプルな役割だけを持つため、コードの見通しが良くなり、処理の追加や組み替えが簡単になります。

---

### 5-4-1 pipelineを使って並行処理をしよう

ここでは、次の3つのステージをつないだパイプラインを作成します。

1. **生成ステージ（`generate`）**：元データ（`1, 2, 3, 4, 5`）をチャネルに流す
2. **加工ステージ1（`double`）**：受け取った値を **2倍** にして次のチャネルに流す
3. **加工ステージ2（`addTen`）**：受け取った値に **10を足して** 次のチャネルに流す

#### サンプルコード

```go
package main

import "fmt"

// ステージ1: 数値を生成してチャネルに流す
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out) // すべて送り終えたら必ずクローズする
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// ステージ2: 受け取った数値を2倍にして次のチャネルに流す
func double(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * 2
		}
	}()
	return out
}

// ステージ3: 受け取った数値に10を足して次のチャネルに流す
func addTen(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n + 10
		}
	}()
	return out
}

func main() {
	// 各ステージをチャネルでつなぐ
	c1 := generate(1, 2, 3, 4, 5)
	c2 := double(c1)
	c3 := addTen(c2)

	// 最終結果を受信して表示する
	for result := range c3 {
		fmt.Println("結果:", result)
	}
}
```

#### 実行結果

```text
結果: 12
結果: 14
結果: 16
結果: 18
結果: 20
```

※ `main` 関数では `addTen(double(generate(1, 2, 3, 4, 5)))` のようにネストしてつなぐこともできます。

#### ポイント

* **各ステージが独立している** `generate`・`double`・`addTen` はそれぞれゴルーチン内で動き、チャネルを介してのみやり取りします。そのため、途中に新しいステージを挟んだり、順番を入れ替えたりするのが非常に簡単です。
* **戻り値を受信専用チャネル（`<-chan int`）にする** 各ステージの関数は、内部で作った出力チャネルを `<-chan int`（受信専用）として返します。これにより、呼び出し元が誤って値を書き込んだり `close` したりするのをコンパイル時に防げます。
* **すべてのステージで `defer close(out)` を徹底する** 前段のチャネルが閉じられると、`for n := range in` のループが抜けて `defer close(out)` が実行され、後段へと順番に終了が伝播します。どこかで閉じ忘れるとパイプライン全体がデッドロックするため注意しましょう。

## 5-5 select で チャネルに応じた処理をしよう

複数のチャネルを同時に待ち受け、\*\*「最初に準備ができた（受信または送信できる）チャネルの処理を実行する」\*\*ために使うのが **`select` 文**です。見た目は `switch` 文に似ていますが、各 `case` にはチャネルの送受信操作を記述します。

---

### 5-5-1 selectの使い方を学ぼう

`select` 文を使うと、複数のゴルーチンから届く結果を効率よく処理したり、タイムアウト処理やノンブロッキング（待たない）処理を書いたりできます。

#### 1. 基本の書き方（複数のチャネルを待ち受ける）

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	// 1秒後に送信するゴルーチン
	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "ch1 からのメッセージ"
	}()

	// 2秒後に送信するゴルーチン
	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "ch2 からのメッセージ"
	}()

	// 2つのチャネルからそれぞれ受信するために2回ループする
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("受信:", msg1)
		case msg2 := <-ch2:
			fmt.Println("受信:", msg2)
		}
	}
}
```

##### 実行結果

```text
受信: ch1 からのメッセージ
受信: ch2 からのメッセージ
```

---

#### 2. `time.After` を使ったタイムアウト処理

`select` と `time.After` を組み合わせると、「指定した時間内にチャネルから値が来なければタイムアウトにする」という処理が非常にシンプルに書けます。

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan string)

	go func() {
		// 処理に3秒かかると想定
		time.Sleep(3 * time.Second)
		ch <- "処理完了"
	}()

	select {
	case res := <-ch:
		fmt.Println("成功:", res)
	case <-time.After(1 * time.Second):
		// 1秒経っても ch から受信できない場合、こちらが実行される
		fmt.Println("エラー: タイムアウトしました")
	}
}
```

##### 実行結果

```text
エラー: タイムアウトしました
```

---

#### 3. `default` 節を使ったノンブロッキング処理

`select` に **`default`** を書くと、どのチャネルも準備ができていない場合にブロック（待機）せず、即座に `default` の処理を実行します。

```go
package main

import "fmt"

func main() {
	ch := make(chan string)

	select {
	case msg := <-ch:
		fmt.Println("受信:", msg)
	default:
		// ch に値がまだ来ていなくても待たずにここへ来る
		fmt.Println("まだメッセージは届いていません")
	}
}
```

##### 実行結果

```text
まだメッセージは届いていません
```

---

#### ポイント

* **同時に準備できた場合はランダムに選ばれる** 複数の `case` が同時に送受信できる状態になった場合、Go言語は公平性を保つためにその中から**ランダムに1つ**を選んで実行します。
* **ループ（`for`）と組み合わせるのが定番** `select` 単体では1つの `case` を実行して終わるため、複数のメッセージを継続的に受け取りたい場合は `for { select { ... } }` のようにループの中に入れて使います。

## 5-6 select で default と break を使おう

`select` 文をループ（`for`）と組み合わせて使う場合、\*\*「どのチャネルも準備ができていないときの処理（`default`）」**や、**「特定の条件でループごと処理を終了させる方法（`break`）」\*\*を覚えておくと、実用的な並行処理がスムーズに書けるようになります。

---

### 5-6-1 selectでdefaultでどのチャネルでもない処理を書こう

`select` 文に **`default`** 節を追加すると、すべての `case`（チャネルの送受信）がブロック状態（準備ができていない状態）だったときに、待機せずに **`default` の処理を実行**します。

これにより、チャネルの到着を待ちながらも、\*\*「待っている間に別の定期処理や進捗表示を行う」\*\*といったノンブロッキング（待たない）処理が可能になります。

#### サンプルコード

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	tick := time.Tick(500 * time.Millisecond)   // 0.5秒ごとに通知
	boom := time.After(1600 * time.Millisecond) // 1.6秒後に終了通知

	for {
		select {
		case <-tick:
			fmt.Println("チック（0.5秒経過）")
		case <-boom:
			fmt.Println("ドカン！（終了）")
			return
		default:
			// どのチャネルも準備できていないときに実行される
			fmt.Println("  . 待機中...")
			time.Sleep(200 * time.Millisecond)
		}
	}
}
```

#### 実行結果（例）

```text
  . 待機中...
  . 待機中...
  . 待機中...
チック（0.5秒経過）
  . 待機中...
  . 待機中...
  . 待機中...
チック（0.5秒経過）
  . 待機中...
  . 待機中...
チック（0.5秒経過）
  . 待機中...
ドカン！（終了）
```

#### ポイント

* **`default` 内で `time.Sleep` を入れないと CPU を100%消費する** `for { select { ... default: } }` のように `default` の中に待機時間がないと、ものすごい勢いでループが回り続け、CPU使用率が跳ね上がってしまいます（ビジーループ）。必要に応じて `time.Sleep` や処理を入れて調整しましょう。

---

### 5-6-2 for文とselect文を途中で抜けよう

`for` 文の中で `select` 文を使っているとき、**単に `break` と書くだけでは `select` 文を抜けるだけで、`for` ループ自体は続いてしまいます**。

`for` ループごと途中で抜けたい場合は、主に次の2つの方法を使います。

#### 方法1：ラベル付き `break` を使う（おすすめ）

`for` 文の前に `loop:` のようなラベルを付け、**`break loop`** と指定することで、外側の `for` ループから確実に抜けられます。

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int)
	done := time.After(600 * time.Millisecond)

	go func() {
		for i := 1; ; i++ {
			ch <- i
			time.Sleep(200 * time.Millisecond)
		}
	}()

loop: // for 文にラベルを付ける
	for {
		select {
		case v := <-ch:
			fmt.Println("受信:", v)
		case <-done:
			fmt.Println("終了通知を受信。ループを抜けます")
			break loop // select ではなく loop (for 文) を抜ける
		}
	}

	// break loop すると、ここへ到達して後続の処理が実行される
	fmt.Println("ループ後の後処理を実行しました")
}
```

##### 実行結果（例）

```text
受信: 1
受信: 2
受信: 3
終了通知を受信。ループを抜けます
ループ後の後処理を実行しました
```

#### 方法2：`return` で関数ごと抜ける

ループの後に実行したい後処理が特になければ、`break` の代わりに **`return`** を書くのが最もシンプルです（後処理が必要な場合は `defer` と組み合わせて使います）。

```go
func receiveLoop(ch <-chan int, done <-chan struct{}) {
	defer fmt.Println("後処理を実行しました")

	for {
		select {
		case v := <-ch:
			fmt.Println("受信:", v)
		case <-done:
			fmt.Println("終了します")
			return // 関数ごと抜ける
		}
	}
}
```

#### ポイント

* 通常の `break` は「一番内側の `for` / `switch` / `select`」を抜ける仕様のため、`for` ＋ `select` の組み合わせで抜けるときは**ラベル付き `break`** を使うと覚えておきましょう。


## 5-7 sync.Mutexを使ったゴルーチンの処理

複数のゴルーチンから**同じ変数や構造体のフィールドに同時に書き込む**と、データの競合（レースコンディション）が起きて値が壊れたり、予期しない結果になったりします。

こうした共有データの排他制御（同時に1つのゴルーチンしかアクセスできないようにロックする仕組み）を行うのが、標準ライブラリ `sync` パッケージの **`sync.Mutex`** です。

---

### 5-7-1 異なるゴルーチンから同じ構造体を書き換えよう

構造体のフィールドに `sync.Mutex` を持たせ、値を読み書きする前後で **`Lock()`** と **`Unlock()`** を呼び出すのが定番パターンです。

#### `sync.Mutex` の2つのメソッド

| メソッド | 役割 |
| :--- | :--- |
| `mu.Lock()` | ロックを取得する（他のゴルーチンがロック中の場合は、解除されるまで待機する） |
| `mu.Unlock()` | ロックを解除する（`defer mu.Unlock()` として使うのが鉄則） |

#### サンプルコード（複数のゴルーチンから安全にカウントアップ）

```go
package main

import (
	"fmt"
	"sync"
)

// Counter 構造体に Mutex を持たせる
type Counter struct {
	mu    sync.Mutex
	Value int
}

// 安全にカウントアップするメソッド（必ずポインターレシーバーにする）
func (c *Counter) Increment() {
	c.mu.Lock()         // ロックを取得
	defer c.mu.Unlock() // 関数終了時に確実にロックを解除
	c.Value++
}

// 安全に現在の値を取得するメソッド
func (c *Counter) GetValue() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Value
}

func main() {
	counter := &Counter{}
	var wg sync.WaitGroup

	// 10個のゴルーチンがそれぞれ100回ずつカウントアップする（合計1000になるはず）
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				counter.Increment()
			}
		}()
	}

	wg.Wait()
	fmt.Println("最終カウント:", counter.GetValue())
}
```

#### 実行結果

```text
最終カウント: 1000
```

※ もし `mu.Lock()` / `mu.Unlock()` を外して実行すると、複数のゴルーチンが同時に `c.Value++` を読み書きしてしまうため、`1000` に満たない数値になることがあります。

#### ポイント

* **`defer c.mu.Unlock()` が鉄則** `Lock()` の直後に `defer c.mu.Unlock()` を書いておけば、処理の途中でエラーが起きたり早期 `return` したりしてもロックの解除漏れによるデッドロックを防げます。
* **Mutex を持つ構造体はコピーしてはいけない** `sync.Mutex` は内部にロック状態を持っているため、構造体を値渡しでコピーするとロックが正しく機能しません。メソッドのレシーバーや関数の引数では必ず\*\*ポインタ（`*Counter`）\*\*で扱いましょう。
* **競合を検出するコマンド** `go run -race main.go` のように `-race` オプションを付けて実行すると、データ競合が起きていないかを自動でチェックできます。