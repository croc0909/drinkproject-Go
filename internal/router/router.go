package router

import (
	"net/http"

	"go-drinkproject/internal/handlers"
	"go-drinkproject/internal/store"
)

// NewRouter 建立整個 API server 的路由表。
// router.go 的工作是「配路由」：決定某個 URL 和 HTTP method 要交給哪個 handler function。
func NewRouter(store store.Store, jwtSecret string) http.Handler {
	// ServeMux 是 Go 標準函式庫內建的路由器。
	mux := http.NewServeMux()

	// 建立飲料與訂單的 handler。
	// 兩個 handler 使用同一個 store，所以它們看到的是同一份飲料與訂單資料。
	authHandler := handlers.NewAuthHandler(store, jwtSecret)
	adminAuthHandler := handlers.NewAdminAuthHandler(store, jwtSecret)
	drinkHandler := handlers.NewDrinkHandler(store)
	orderHandler := handlers.NewOrderHandler(store, jwtSecret)

	// 健康檢查 API，通常用來確認 server 是否還活著。
	mux.HandleFunc("GET /health", healthCheck)

	// 會員登入相關 API。
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.HandleFunc("GET /api/me", authHandler.Me)
	mux.HandleFunc("GET /api/me/orders", orderHandler.MyOrders)

	// 管理員登入相關 API。
	mux.HandleFunc("POST /api/admin/login", adminAuthHandler.Login)

	// 飲料相關 API。
	// /api/drinks 取得全部飲料；/api/drinks/{id} 取得單一飲料。
	mux.HandleFunc("/api/drinks", drinkHandler.ListDrinks)
	mux.HandleFunc("/api/drinks/", drinkHandler.GetDrink)

	// 訂單相關 API。
	// /api/orders 可以查詢全部訂單或建立訂單；/api/orders/{id} 可以查詢單一訂單或更新狀態。
	mux.HandleFunc("/api/orders", orderHandler.Orders)
	mux.HandleFunc("/api/orders/", orderHandler.OrderByID)

	// 包上一層 CORS middleware，讓前端 App 可以呼叫這個後端 API。
	return withCORS(mux)
}

// healthCheck 回傳 server 狀態。
// 只要看到 {"status":"ok"}，就代表 API server 有正常回應。
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// withCORS 是一個簡單的 middleware。
// 它會在每個 response 加上 CORS header，讓前端能跨來源呼叫 API。
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// 瀏覽器有時會先送 OPTIONS request 詢問後端允不允許跨來源請求。
		// 這種請求不需要進到真正的 API handler，直接回 204 即可。
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// 把 request 交給下一層，也就是真正的 mux/router。
		next.ServeHTTP(w, r)
	})
}
