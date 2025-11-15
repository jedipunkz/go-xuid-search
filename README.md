# go-xuid-search

Xbox ゲーマータグから XUID を取得する Go CLI ツール

## 概要

このツールは、Xbox のゲーマータグを入力として受け取り、[PlayerDB API](https://playerdb.co/) を使用して XUID (Xbox User ID) を取得します。

## インストール

```bash
go install github.com/jedipunkz/go-xuid-search@latest
```

または、ソースからビルド:

```bash
git clone https://github.com/jedipunkz/go-xuid-search.git
cd go-xuid-search
go build
```

## 使い方

```bash
go-xuid-search <gamertag>
```

### 例

```bash
go-xuid-search "YourGamertag"
```

### 出力

```
Gamertag: YourGamertag
XUID (hex): 2535405091234567
XUID (dec): 2535405091234567
```

## 必要要件

- Go 1.21 以上

## ライセンス

MIT
