# Docker 初期状態リセット手順書

Docker のコンテナ・イメージ・ボリューム・ネットワーク・ビルドキャッシュを削除し、初期状態に近いクリーンな状態に戻すための手順です。

> **⚠️ 警告（データ消失の注意）** 以下の操作は元に戻せません。特に `--volumes`（`-v`）や `docker volume rm` を実行すると、MySQL や PostgreSQL などのデータベース領域を含む名前付きボリュームがすべて削除されます。必要なデータがある場合は、事前に必ずバックアップを取得してください。

---

## 1. 一括リセット手順

### ステップ1：稼働中・停止中のコンテナをすべて削除

```bash
docker rm -f $(docker ps -aq)
```

* **確認:** `docker ps -a` を実行し、ヘッダのみでコンテナが表示されないことを確認します。

### ステップ2：イメージ・ボリューム・ネットワーク・キャッシュを一括削除

```bash
docker system prune -a --volumes -f
```

* **確認:** 以下のコマンドを実行し、一覧が空になっていることを確認します。

  ```bash
  docker images
  docker volume ls
  ```

---

## 2. 残存したボリュームを削除する手順

`docker system prune` を実行しても、`docker volume ls` にボリューム（例：`ch04-postgres-sqlc_pgdata`）が残っている場合は、個別に削除します。

### 基本の削除コマンド

```bash
docker volume rm <ボリューム名>
```

**実行例：**

```bash
docker volume rm ch04-postgres-sqlc_pgdata
```

### 「volume is in use」等で消えない場合の対処

どこかのコンテナ（停止中も含む）がボリュームを参照しているため、以下の手順で切り分けて削除します。

1. **参照しているコンテナを特定する**

   ```bash
   docker ps -a --filter "volume=<ボリューム名>"
   ```
2. **該当コンテナを削除してからボリュームを削除する**

   ```bash
   docker rm -f <コンテナ名またはID>
   docker volume rm <ボリューム名>
   ```
3. **確認** `docker volume ls` を再実行し、対象が表示されないことを確認します。

※ 別プロジェクトの Docker Compose で管理されている場合は、該当ディレクトリで `docker compose down -v` を実行することでも削除できます。

---

## 3. ネットワークの確認（正常なデフォルト状態）

以下のコマンドでネットワークの状態を確認します。

```bash
docker network ls
```

**正常なデフォルト状態：**

```text
NETWORK ID     NAME      DRIVER    SCOPE
951b82dcf893   bridge    bridge    local
1bda2fc2d1c2   host      host      local
44784ca39d78   none      null      local
```

* **`bridge` / `host` / `none`** の3つは Docker が標準で用意している組み込みネットワークです。**空にならないのが正常**であり、削除する必要はありません。
* これら3つ**以外**のカスタムネットワークが残っている場合は、`docker network rm <ネットワーク名>` で削除できます。

---

## 4. 補足：その他の安全な削除・完全初期化

* **プロジェクト単位で安全に削除したい場合（推奨）** 同じホスト上で別のプロジェクトも動いている場合は、一括削除ではなく対象プロジェクトのディレクトリで以下を実行します。

  ```bash
  docker compose down -v --rmi all
  ```
* **Docker Desktop 自体の設定まで完全初期化したい場合** Docker Desktop の **Troubleshoot（トラブルシューティング）** メニューから **Reset to factory defaults**（工場出荷状態にリセット）を実行します。

