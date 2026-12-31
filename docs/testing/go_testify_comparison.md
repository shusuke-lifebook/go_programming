# Goのテスト：標準 `testing` と `github.com/stretchr/testify` の比較

Go言語のテストコードを書く際、標準ライブラリの **`testing`** だけで完結させるか、代表的なサードパーティライブラリ **`github.com/stretchr/testify`** を利用するかは、プロジェクトでよく議論されるポイントです。

ここでは両者の違いと、`testify` を利用するかどうかを判断する基準をまとめます。

---

## 1. 結論（選び方の基本）

* **標準 `testing`（+ `cmp`）を選ぶべきケース**
  * 外部依存を増やしたくない（標準ライブラリのみで完結させたい）
  * Go公式のイディオム（`if got != want`）を重視する文化・チームである
  * 複雑なモックやテストスイート機能を必要としない小〜中規模のプロジェクト
* **`github.com/stretchr/testify` を選ぶべきケース**
  * アサーション（`assert.Equal` など）でテストコードの記述量を減らし、可読性を高めたい
  * テスト失敗時の差分（diff）を見やすくしたい（特に構造体やスライス）
  * `require` パッケージで「前提条件が失敗したら即座にテストを中断したい」ケースが多い
  * `suite`（テスト前後のセットアップ・ティアダウン）や `mock` を活用したい

---

## 2. 機能・特性の比較

| 観点 | 標準 `testing` | `github.com/stretchr/testify` |
| :--- | :--- | :--- |
| **依存関係** | なし（標準ライブラリ） | 外部依存（`go.mod` に追加） |
| **記述量・簡潔さ** | やや冗長（`if got != want { t.Errorf(...) }`） | 簡潔（`assert.Equal(t, want, got)`） |
| **失敗時の差分表示** | 自分でフォーマットして出力する必要がある | 構造体・マップ・スライスの差分を自動で見やすく表示 |
| **エラー時の継続／中断** | `t.Errorf`（継続）と `t.Fatalf`（中断）を使い分け | `assert`（継続）と `require`（中断）を使い分け |
| **学習コスト** | 非常に低い | 低い（ただし独自ルールに慣れる必要あり） |
| **モック機能** | なし（自前でインターフェースを実装） | `mock` パッケージあり（`testify/mock`） |

---

## 3. コードの書き方の違い

### 標準 `testing` の例

```go
package calc

import "testing"

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5

	if got != want {
		t.Errorf("Add(2, 3) = %d; want %d", got, want)
	}
}
```

### `github.com/stretchr/testify` の例

```go
package calc

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5

	// 失敗してもテストを続行したい場合
	assert.Equal(t, want, got, "計算結果が期待値と一致しません")

	// 失敗した時点でテストを即座に終了したい場合（nilチェックやerrorチェックに便利）
	err := doSomething()
	require.NoError(t, err)
}
```

---

## 4. `testify` 導入時の実務上の注意点

`testify` を採用する場合は、以下のルールをチームで決めておくとコードが統一されます。

* **`assert` と `require` を正しく使い分ける**
  * 後続の処理が `nil` ポインタ参照（panic）になる可能性があるチェック（`err` やオブジェクト生成など）には **`require`** を使う
  * 複数の値をまとめて検証したい箇所には **`assert`** を使う
* **引数の順番は `expected, actual`（期待値、実際の値）**
  * `assert.Equal(t, want, got)` の順で渡すのが規約です。逆にすると失敗時のログが紛らわしくなります。
* **テーブル駆動テストとの組み合わせ**
  * `testify` を使う場合でも、Goの定番であるテーブル駆動テスト（`t.Run`）と組み合わせるのがおすすめです。
