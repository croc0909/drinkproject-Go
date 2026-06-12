package main

import (
	"log"
	"net/http"
	"os"

	"go-drinkproject/internal/router"
	"go-drinkproject/internal/store"
)

// main 是整個後端程式的入口點。
// 執行 `go run ./cmd/server` 時，Go 會從這個 function 開始跑。
func main() {
	// openStore 會決定這次 server 要使用哪一種資料來源：
	// 1. 有設定 MYSQL_DSN：連到 MySQL。
	// 2. 沒設定 MYSQL_DSN：使用 MemoryStore，資料只存在記憶體裡。
	appStore := openStore()
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Println("JWT_SECRET is empty; using development secret")
		jwtSecret = "dev-secret"
	}

	// MySQLStore 有 Close 方法，可以在 server 結束時關閉資料庫連線。
	// MemoryStore 沒有 Close 方法，所以這裡用 type assertion 檢查有沒有實作 Close。
	if closer, ok := appStore.(interface{ Close() error }); ok {
		defer closer.Close()
	}

	// 建立 router，並把同一個 store 傳進去。
	// router 會再把 store 交給不同 handler，讓飲料 API 和訂單 API 操作同一份資料。
	serverRouter := router.NewRouter(appStore, jwtSecret)

	// 設定 HTTP server 要監聽的 port。
	// ":8080" 代表使用本機的 8080 port，例如 http://localhost:8080。
	addr := ":8080"
	log.Printf("drink order API is running at http://localhost%s", addr)

	// 啟動 HTTP server。
	// 第二個參數 serverRouter 負責決定每個網址要交給哪個 handler 處理。
	if err := http.ListenAndServe(addr, serverRouter); err != nil {
		log.Fatal(err)
	}
}

func openStore() store.Store {
	// MYSQL_DSN 是 MySQL 連線字串，例如：
	// root:password@tcp(127.0.0.1:3306)/drink_order?parseTime=true&charset=utf8mb4&loc=Local
	// 這種設定通常不直接寫死在程式碼裡，避免把資料庫密碼提交到 Git。
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		log.Println("MYSQL_DSN is empty; using in-memory store")
		return store.NewMemoryStore()
	}

	// NormalizeDSN 會補上 parseTime=true，讓 MySQL 的 TIMESTAMP 可以轉成 Go 的 time.Time。
	// NewMySQLStore 會建立資料庫連線，並用 Ping 確認真的連得上。
	mysqlStore, err := store.NewMySQLStore(store.NormalizeDSN(dsn))
	if err != nil {
		log.Fatalf("failed to connect mysql: %v", err)
	}

	log.Println("connected to mysql")
	return mysqlStore
}
