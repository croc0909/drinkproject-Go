package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go-drinkproject/internal/models"
	"go-drinkproject/internal/store"
)

// OrderHandler 負責處理所有「訂單」相關的 HTTP API。
// 它會接收前端傳來的 JSON，驗證資料，然後呼叫 store 建立或查詢訂單。
type OrderHandler struct {
	store     store.Store
	jwtSecret string
}

// NewOrderHandler 建立一個 OrderHandler。
// router.go 會呼叫這個 function，並把共用的 Store 傳進來。
func NewOrderHandler(store store.Store, jwtSecret string) *OrderHandler {
	return &OrderHandler{
		store:     store,
		jwtSecret: jwtSecret,
	}
}

// Orders 處理 /api/orders。
// GET 代表查詢所有訂單；POST 代表建立新訂單。
func (h *OrderHandler) Orders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listOrders(w, r)
	case http.MethodPost:
		h.createOrder(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// OrderByID 處理 /api/orders/{id} 和 /api/orders/{id}/status。
// 如果 URL 結尾是 /status，就交給 updateOrderStatus；否則就是查詢單一訂單。
func (h *OrderHandler) OrderByID(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/status") {
		h.updateOrderStatus(w, r)
		return
	}

	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id, err := parseOrderID(r.URL.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid order id")
		return
	}

	order, ok := h.store.GetOrder(id)
	if !ok {
		writeError(w, http.StatusNotFound, "order not found")
		return
	}

	writeJSON(w, http.StatusOK, order)
}

// listOrders 處理 GET /api/orders。
// 功能是取得所有訂單資料。
func (h *OrderHandler) listOrders(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.ListOrders())
}

// MyOrders 處理 GET /api/me/orders。
// 功能是依照 Authorization: Bearer token 取得目前登入客戶的所有訂單。
func (h *OrderHandler) MyOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID, err := userIDFromRequest(r, h.jwtSecret)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid or missing token")
		return
	}

	if _, ok := h.store.GetUserByID(userID); !ok {
		writeError(w, http.StatusUnauthorized, "invalid or missing token")
		return
	}

	writeJSON(w, http.StatusOK, h.store.ListOrdersByUserID(userID))
}

// createOrder 處理 POST /api/orders。
// 功能是讀取前端送來的 JSON、驗證資料，並建立一張新訂單。
func (h *OrderHandler) createOrder(w http.ResponseWriter, r *http.Request) {
	var req models.CreateOrderRequest

	userID, err := userIDFromRequest(r, h.jwtSecret)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid or missing token")
		return
	}

	// 把 request body 裡的 JSON 轉成 CreateOrderRequest struct。
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	// 檢查必要欄位，例如 customer_name、items、quantity。
	if err := validateCreateOrderRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// 真正建立訂單的邏輯交給 store。
	// store 會負責查飲料、計算價格、存入訂單。
	order, err := h.store.CreateOrder(userID, req)
	if err != nil {
		if errors.Is(err, store.ErrDrinkNotFound) {
			writeError(w, http.StatusBadRequest, "drink not found or unavailable")
			return
		}
		if errors.Is(err, store.ErrUserNotFound) {
			writeError(w, http.StatusBadRequest, "user not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to create order")
		return
	}

	writeJSON(w, http.StatusCreated, order)
}

// updateOrderStatus 處理 PATCH /api/orders/{id}/status。
// 功能是更新指定訂單的狀態，例如 pending -> making。
func (h *OrderHandler) updateOrderStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	adminID, err := adminIDFromRequest(r, h.jwtSecret)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid or missing admin token")
		return
	}

	admin, err := h.store.GetAdminByID(adminID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid or missing admin token")
		return
	}

	if !hasAdminRole(admin.Roles, "super_admin") {
		writeError(w, http.StatusForbidden, "permission denied")
		return
	}

	// 從 URL 解析出訂單 ID。
	// 例如 /api/orders/1/status 會先去掉 /status，再解析出 1。
	id, err := parseOrderID(strings.TrimSuffix(r.URL.Path, "/status"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid order id")
		return
	}

	var req models.UpdateOrderStatusRequest

	// 把 request body 裡的 JSON 轉成 UpdateOrderStatusRequest struct。
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	// 確認前端傳來的狀態是不是系統允許的狀態。
	if !isValidOrderStatus(req.Status) {
		writeError(w, http.StatusBadRequest, "invalid order status")
		return
	}

	// 呼叫 store 更新訂單狀態。
	order, err := h.store.UpdateOrderStatus(id, req.Status)
	if err != nil {
		if errors.Is(err, store.ErrOrderNotFound) {
			writeError(w, http.StatusNotFound, "order not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to update order")
		return
	}

	writeJSON(w, http.StatusOK, order)
}

func hasAdminRole(roles []string, target string) bool {
	for _, role := range roles {
		if role == target {
			return true
		}
	}

	return false
}

// validateCreateOrderRequest 檢查建立訂單時的必要欄位。
// 這一層主要負責 request 格式驗證，避免髒資料進到 store。
func validateCreateOrderRequest(req models.CreateOrderRequest) error {
	if strings.TrimSpace(req.CustomerName) == "" {
		return errors.New("customer_name is required")
	}

	if len(req.Items) == 0 {
		return errors.New("items is required")
	}

	for _, item := range req.Items {
		if item.DrinkID <= 0 {
			return errors.New("drink_id must be greater than 0")
		}

		if item.Quantity <= 0 {
			return errors.New("quantity must be greater than 0")
		}
	}

	return nil
}

// isValidOrderStatus 檢查訂單狀態是否合法。
// 只有 models.go 裡定義的狀態可以被接受。
func isValidOrderStatus(status models.OrderStatus) bool {
	switch status {
	case models.OrderStatusPending,
		models.OrderStatusMaking,
		models.OrderStatusFinished,
		models.OrderStatusCanceled:
		return true
	default:
		return false
	}
}

// parseOrderID 從 URL path 解析出訂單 ID。
// 例如 /api/orders/1 會解析出數字 1。
func parseOrderID(path string) (int, error) {
	idText := strings.TrimPrefix(path, "/api/orders/")
	return strconv.Atoi(idText)
}
