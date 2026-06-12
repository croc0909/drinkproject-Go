package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"go-drinkproject/internal/store"
)

// DrinkHandler 負責處理所有「飲料」相關的 HTTP API。
// 它不直接保存資料，而是透過 store 去讀取飲料資料。
type DrinkHandler struct {
	store store.Store
}

// NewDrinkHandler 建立一個 DrinkHandler。
// router.go 會呼叫這個 function，並把共用的 Store 傳進來。
func NewDrinkHandler(store store.Store) *DrinkHandler {
	return &DrinkHandler{store: store}
}

// ListDrinks 處理 GET /api/drinks。
// 功能是取得所有可顯示的飲料資料，回傳給 iOS App 或其他前端。
func (h *DrinkHandler) ListDrinks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, h.store.ListDrinks())
}

// GetDrink 處理 GET /api/drinks/{id}。
// 功能是根據 URL 裡的飲料 ID，取得單一飲料詳細資料。
func (h *DrinkHandler) GetDrink(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id, err := parseIDFromPath(r.URL.Path, "/api/drinks/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid drink id")
		return
	}

	drink, ok := h.store.GetDrink(id)
	if !ok {
		writeError(w, http.StatusNotFound, "drink not found")
		return
	}

	writeJSON(w, http.StatusOK, drink)
}

// parseIDFromPath 從 URL path 中解析出 ID。
// 例如 path 是 /api/drinks/1，prefix 是 /api/drinks/，最後會解析出數字 1。
func parseIDFromPath(path string, prefix string) (int, error) {
	idText := strings.TrimPrefix(path, prefix)
	return strconv.Atoi(idText)
}
