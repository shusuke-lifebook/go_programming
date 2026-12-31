# Goのロギング：`log/slog` と `go.uber.org/zap` の違い

Go言語で構造化ログを扱う際の代表的な選択肢として、Go 1.21 から標準ライブラリに導入された **`log/slog`** と、長年の定番であるサードパーティライブラリ **`go.uber.org/zap`** があります。

ここでは両者の違いと、プロジェクトに応じた選び方の基準をまとめます。

---

## 1. 結論（選び方の基本）

* **標準 `log/slog` を選ぶべきケース**
  * 新規プロジェクトや教材・サンプルコード（外部依存を増やしたくない）
  * チームメンバーの習熟度に差があり、標準的なAPIで統一したい
  * 通常のWeb API・バッチ・CLIで十分なパフォーマンスが出ればよい
* **`go.uber.org/zap` を選ぶべきケース**
  * 既存のリポジトリや社内基盤がすでに `zap` で統一されている
  * 極限のレイテンシやゼロアロケーション志向の性能要件がある
  * 高度な `zapcore` のカスタマイズ（サンプリングや出力先分割など）を突き詰めたい

---

## 2. 機能・特性の比較

| 観点 | 標準 `log/slog` | `go.uber.org/zap` |
| :--- | :--- | :--- |
| **依存関係** | なし（標準ライブラリ） | 外部依存（`go.mod` に追加） |
| **APIの安定性・寿命** | Go本体と一体で長期保証 | ライブラリのバージョン追従が必要 |
| **構造化ログ・JSON出力** | 標準対応（`TextHandler` / `JSONHandler`） | 標準対応（`NewProduction` / `NewDevelopment` 等） |
| **コンテキスト伝播** | `InfoContext` など標準メソッドで素直に扱える | 自前ラップやミドルウェア設計が前提 |
| **性能（アロケーション）** | 実用上十分高速（`LogAttrs` 等でさらに改善） | 非常に高速（ゼロアロケーション志向の設計） |
| **学習コスト・引き継ぎ** | 低い（Goの新しい定番） | やや高い（`Logger` / `SugaredLogger` の使い分け） |

---

## 3. コードの書き方の違い

### 標準 `log/slog` の例

```go
package main

import (
	"log/slog"
	"os"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("サーバーを起動しました",
		slog.String("env", "production"),
		slog.Int("port", 8080),
	)
}
```

### `go.uber.org/zap` の例

```go
package main

import (
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync() // バッファのフラッシュ

	logger.Info("サーバーを起動しました",
		zap.String("env", "production"),
		zap.Int("port", 8080),
	)
}
```

---

## 4. 実務での共通の注意点（どちらを選んでも重要）

ライブラリ選び以上に、以下の運用設計が品質に直結します。

* **ログレベルと機密情報のマスク**
  * 本番環境で `DEBUG` ログが出力されないように環境変数で制御する
  * パスワード、認証トークン、個人情報（PII）がログに混入しないようルール化する
* **リクエストID・トレースIDの付与**
  * HTTPミドルウェアや `context.Context` 経由でリクエスト単位のIDを差し込むことで、監視基盤（Datadog / CloudWatch / Grafana 等）での追跡が容易になる
