package database

import (
	"context"
	"crypto/tls"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRedisClientWithRetry(ctx context.Context) (*redis.Client, error) {
	// 環境変数から接続設定値を取得
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	// パスワード設定（本番環境用）
	password := os.Getenv("REDIS_PASSWORD")

	// Redisの論理データベース番号 (0〜15のインデックス。デフォルトは0)
	db := 0
	if dbStr := os.Getenv("REDIS_DB"); dbStr != "" {
		if parsedDB, err := strconv.Atoi(dbStr); err == nil {
			db = parsedDB
		}
	}

	// Redisとの接続確立までの制限時間の設定
	dialTimeout := 5 * time.Second
	if dt := os.Getenv("REDIS_DIAL_TIMEOUT"); dt != "" {
		if sec, err := strconv.Atoi(dt); err == nil {
			dialTimeout = time.Duration(sec) * time.Second
		}
	}

	// Redisからのレスポンスを待つ制限時間の設定
	readTimeout := 3 * time.Second
	if rt := os.Getenv("REDIS_READ_TIMEOUT"); rt != "" {
		if sec, err := strconv.Atoi(rt); err == nil {
			readTimeout = time.Duration(sec) * time.Second
		}
	}

	// Redisにリクエストを書き込む（送信する）処理の制限時間の設定
	writeTimeout := 3 * time.Second
	if wt := os.Getenv("REDIS_WRITE_TIMEOUT"); wt != "" {
		if sec, err := strconv.Atoi(wt); err == nil {
			writeTimeout = time.Duration(sec) * time.Second
		}
	}

	// 通信の暗号化設定（本番環境用）
	var tlsConfig *tls.Config
	if os.Getenv("REDIS_TLS") == "true" {
		tlsConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	// Redisへの接続失敗時のリトライ回数
	retryCount := 5
	if rc := os.Getenv("REDIS_RETRY_COUNT"); rc != "" {
		if parsedRC, err := strconv.Atoi(rc); err == nil {
			retryCount = parsedRC
		}
	}

	// Redisクライアントの設定
	rdb := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  dialTimeout,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		TLSConfig:    tlsConfig,
	})

	// 接続確認（リトライ有り）
	var err error
	for i := 0; i < retryCount; i++ {
		if err = rdb.Ping(ctx).Err(); err == nil {
			return rdb, nil
		}

		fmt.Printf("redis ping failed, retrying... (%d/%d)\n", i+1, retryCount)
		time.Sleep(1 * time.Second)
	}

	return nil, fmt.Errorf("failed to connect to Redis after %d retries: %w", retryCount, err)
}
