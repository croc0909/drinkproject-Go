package handlers

import (
	"encoding/json"
	"net/http"

	"go-drinkproject/internal/models"
)

// writeJSON 統一處理成功 response。
// 它會設定 Content-Type、HTTP 狀態碼，並把 Go struct 轉成 JSON 回傳給前端。
func writeJSON(w http.ResponseWriter, statusCode int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(value)
}

// writeError 統一處理錯誤 response。
// 這樣每個 API 發生錯誤時，都會回傳相同格式：{"error":"錯誤訊息"}。
func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, models.ErrorResponse{Error: message})
}
