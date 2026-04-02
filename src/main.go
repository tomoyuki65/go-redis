package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"

	"go-redis/internal/infrastructure/database"
)

// Redisへのデータ登録用リクエストボディの構造体
type SetRedisRequestBody struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	TTLSeconds int    `json:"ttlSeconds"`
	Mode       string `json:"mode"`
	KeepTTL    bool   `json:"keepTTL"`
}

func main() {
	// echoのルーター設定
	e := echo.New()

	e.GET("/", func(c echo.Context) error {
		// レスポンス結果の設定
		res := map[string]string{
			"message": "Hello World !!",
		}

		return c.JSON(http.StatusOK, res)
	})

	// サンプルAPIを追加
	apiV1 := e.Group("/api/v1")

	// Redisへのデータ登録
	apiV1.POST("/redis/set", func(c echo.Context) error {
		// リクエストボディの取得
		var reqBody SetRedisRequestBody
		if err := c.Bind(&reqBody); err != nil {
			return err
		}

		// チェック処理（ライブラリは使わずKey、Value、Modeの必須チェック）
		if reqBody.Key == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "key is required")
		}
		if reqBody.Value == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "value is required")
		}
		if reqBody.Mode == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "mode is required")
		}

		// TTL設定（デフォルト0）
		var ttl time.Duration = 0
		if reqBody.TTLSeconds > 0 {
			ttl = time.Duration(reqBody.TTLSeconds) * time.Second
		}

		ctx := c.Request().Context()

		// redisクライアントの取得
		rdb, err := database.NewRedisClientWithRetry(ctx)
		if err != nil {
			errMsg := fmt.Sprintf("failed to get redis client: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, errMsg)
		}

		// データ登録処理
		switch reqBody.Mode {
		case "create": // オプション「NX」（キーが存在しない場合のみ登録）
			if err := rdb.SetArgs(ctx, reqBody.Key, reqBody.Value, redis.SetArgs{
				Mode: "NX",
				TTL:  ttl,
			}).Err(); err != nil {
				errMsg := fmt.Sprintf("failed to set redis: %v", err)
				return echo.NewHTTPError(http.StatusInternalServerError, errMsg)
			}
		case "update": // オプション「XX」（キーが存在する場合のみ更新）
			// KeepTTL対応
			if reqBody.KeepTTL {
				ttlVal, err := rdb.TTL(ctx, reqBody.Key).Result()
				if err != nil {
					errMsg := fmt.Sprintf("failed to set redis: %v", err)
					return echo.NewHTTPError(http.StatusInternalServerError, errMsg)
				}
				if ttlVal > 0 {
					ttl = ttlVal
				}
			}

			if err := rdb.SetArgs(ctx, reqBody.Key, reqBody.Value, redis.SetArgs{
				Mode: "XX",
				TTL:  ttl,
			}).Err(); err != nil {
				errMsg := fmt.Sprintf("failed to set redis: %v", err)
				return echo.NewHTTPError(http.StatusInternalServerError, errMsg)
			}
		case "upsert": // 通常
			// KeepTTL対応
			if reqBody.KeepTTL {
				ttlVal, err := rdb.TTL(ctx, reqBody.Key).Result()
				if err != nil {
					errMsg := fmt.Sprintf("failed to set redis: %v", err)
					return echo.NewHTTPError(http.StatusInternalServerError, errMsg)
				}
				if ttlVal > 0 {
					ttl = ttlVal
				}
			}

			if err = rdb.Set(ctx, reqBody.Key, reqBody.Value, ttl).Err(); err != nil {
				errMsg := fmt.Sprintf("failed to set redis: %v", err)
				return echo.NewHTTPError(http.StatusInternalServerError, errMsg)
			}
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to set redis: invalid mode")
		}

		return c.JSON(http.StatusOK, map[string]string{
			"message": "OK",
		})
	})

	// Redisからデータ取得（文字列）
	apiV1.GET("/redis/get/:key", func(c echo.Context) error {
		// リクエストパラメータの取得
		key := c.Param("key")
		if key == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "key is required")
		}

		ctx := c.Request().Context()

		// redisクライアントの取得
		rdb, err := database.NewRedisClientWithRetry(ctx)
		if err != nil {
			errMsg := fmt.Sprintf("failed to get redis client: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, errMsg)
		}

		// データ取得処理
		val, err := rdb.Get(ctx, key).Result()
		if err != nil {
			// キーが存在しない場合は空のオブジェクトを返す
			if err == redis.Nil {
				return c.JSON(http.StatusOK, map[string]interface{}{})
			}

			errMsg := fmt.Sprintf("failed to get redis: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, errMsg)
		}

		return c.JSON(http.StatusOK, map[string]string{
			"value": val,
		})
	})

	// Redisからデータ削除
	apiV1.DELETE("/redis/del/:key", func(c echo.Context) error {
		// リクエストパラメータの取得
		key := c.Param("key")
		if key == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "key is required")
		}

		ctx := c.Request().Context()

		// redisクライアントの取得
		rdb, err := database.NewRedisClientWithRetry(ctx)
		if err != nil {
			errMsg := fmt.Sprintf("failed to get redis client: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, errMsg)
		}

		// データ削除処理
		res, err := rdb.Del(ctx, key).Result()
		if err != nil {
			errMsg := fmt.Sprintf("failed to delete redis: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, errMsg)
		}

		// キーが存在しない場合はエラー
		if res == 0 {
			return echo.NewHTTPError(http.StatusNotFound, "key not found")
		}

		return c.NoContent(http.StatusNoContent)
	})

	// ログ出力
	slog.Info("start go-redis")

	// サーバー起動
	e.Logger.Fatal(e.Start(":8080"))
}
