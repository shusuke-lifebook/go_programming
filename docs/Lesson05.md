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

## 5-3 2つのゴルーチンで値を送受信しよう

## 5-4 pipelineによる並行処理

## 5-5 select で チャネルに応じた処理をしよう

## 5-6 select で default と break を使おう

## 5-7 sync.Mutexを使ったゴルーチンの処理