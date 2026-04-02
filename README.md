# Go言語からRedisを使うためのサンプル
Docker環境でGo言語（Golang）からRedisを使う方法についてのサンプルです。  
  
<br>
  
## 動作要件
- Go: 1.26.1
- Echo: v4.15.1
- go-redis: v9.18.0
  
<br>
  
## ローカル開発環境構築
### 1. 環境変数ファイルをリネーム
```
cp ./.env.example ./.env
```  
  
### 2. コンテナのビルドと起動
```
docker compose build --no-cache
docker compose up -d
```  
  
### 3. コンテナの停止・削除
```
docker compose down
```  
> ※ボリュームも合わせて削除したい場合は、オプション「-v」を付けて実行して下さい。（例：docker compose down -v）  
  
<br>
  
## コード修正後に使うコマンド
ローカルサーバー起動中に以下のコマンドを実行可能です。  
  
### 1. go.modの修正
```
docker compose exec api go mod tidy
```  
  
### 2. フォーマット修正
```
docker compose exec api go fmt ./...
```  
  
### 3. コード解析チェック
```
docker compose exec api staticcheck ./...
```  
  
<br>
  
## サンプルAPIのエンドポイント
**Base URL**  
http://localhost:8080
  
---
  
### GET /
ルート（Hello World）
  
---
  
### POST /api/v1/redis/set
Redisへのデータ登録  
  
#### ・Request Bodyの例
```json
{
  "key": "キー名",
  "value": "キーの値（文字列）",
  "ttlSeconds": 0,
  "mode": "create",  // create/update/upsert
  "keepTTL": false   // false/true
}
```
  
---
  
### GET /api/v1/redis/get/:key
Redisからのデータ取得  
  
---
  
### DELETE /api/v1/redis/del/:key
Redisからのデータ削除  
  
<br>
  
## 参考記事  
[・Go言語（Golang）でRedisの使い方｜Docker環境構築＋サンプルAPI](https://golang.tomoyuki65.com/golang-redis-docker-api)  
  