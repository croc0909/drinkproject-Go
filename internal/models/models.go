package models

import "time"

// Drink 代表一個飲料商品。
// 這個 struct 會被用在「飲料列表」和「單一飲料詳細資料」API 的 response。
type Drink struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	ImageURL    string `json:"image_url"`
	Category    string `json:"category"`
	IsAvailable bool   `json:"is_available"`
}

// User 代表 App 使用者。
// password_hash 只會存在資料庫，不會出現在 API response 裡。
type User struct {
	ID    int    `json:"id"`
	Phone string `json:"phone"`
	Name  string `json:"name"`
}

// Admin 代表後台管理員。
// password_hash 只會存在資料庫，不會出現在 API response 裡。
type Admin struct {
	ID     int      `json:"id"`
	Name   string   `json:"name"`
	Email  string   `json:"email"`
	Status string   `json:"status"`
	Roles  []string `json:"roles"`
}

// OrderStatus 代表訂單狀態。
// 使用自訂型別可以讓程式更清楚地知道這個字串是「訂單狀態」，不是一般文字。
type OrderStatus string

// 訂單可以使用的狀態。
// 前端更新訂單狀態時，只應該傳這幾種值。
const (
	OrderStatusPending  OrderStatus = "pending"
	OrderStatusMaking   OrderStatus = "making"
	OrderStatusFinished OrderStatus = "finished"
	OrderStatusCanceled OrderStatus = "canceled"
)

// OrderItem 代表訂單中的一個品項。
// 例如一張訂單裡有 2 杯珍珠奶茶、1 杯檸檬紅茶，就會有兩個 OrderItem。
type OrderItem struct {
	DrinkID   int    `json:"drink_id"`
	DrinkName string `json:"drink_name"`
	Quantity  int    `json:"quantity"`
	Sweetness string `json:"sweetness"`
	IceLevel  string `json:"ice_level"`
	UnitPrice int    `json:"unit_price"`
	Subtotal  int    `json:"subtotal"`
}

// Order 代表一張完整訂單。
// 這個 struct 會被用在建立訂單、查詢訂單列表、查詢單一訂單的 response。
type Order struct {
	ID           int         `json:"id"`
	OrderNo      string      `json:"order_no"`
	UserID       int         `json:"-"`
	CustomerName string      `json:"customer_name"`
	Phone        string      `json:"phone"`
	Items        []OrderItem `json:"items"`
	TotalPrice   int         `json:"total_price"`
	Status       OrderStatus `json:"status"`
	CreatedAt    time.Time   `json:"created_at"`
}

// CreateOrderRequest 代表「建立訂單」時，前端要送給後端的 JSON 格式。
// 注意：前端不用送總價，總價應該由後端根據飲料價格和數量計算。
type CreateOrderRequest struct {
	CustomerName string                   `json:"customer_name"`
	Phone        string                   `json:"phone"`
	Items        []CreateOrderItemRequest `json:"items"`
}

// CreateOrderItemRequest 代表建立訂單時，前端送來的單一品項。
// 前端只需要告訴後端飲料 ID、數量、甜度、冰塊，不需要傳飲料名稱或價格。
type CreateOrderItemRequest struct {
	DrinkID   int    `json:"drink_id"`
	Quantity  int    `json:"quantity"`
	Sweetness string `json:"sweetness"`
	IceLevel  string `json:"ice_level"`
}

// UpdateOrderStatusRequest 代表「更新訂單狀態」時，前端要送給後端的 JSON 格式。
type UpdateOrderStatusRequest struct {
	Status OrderStatus `json:"status"`
}

// RegisterRequest 代表註冊時前端要送來的資料。
type RegisterRequest struct {
	Phone    string `json:"phone"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

// LoginRequest 代表登入時前端要送來的資料。
type LoginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

// AdminLoginRequest 代表管理員登入時前端要送來的資料。
type AdminLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse 是註冊與登入成功後的統一回應格式。
type AuthResponse struct {
	User  User   `json:"user"`
	Token string `json:"token"`
}

// AdminAuthResponse 是管理員登入成功後的回應格式。
type AdminAuthResponse struct {
	Admin Admin  `json:"admin"`
	Token string `json:"token"`
}

// ErrorResponse 是統一的錯誤回應格式。
// 例如後端回傳 {"error":"drink not found"}，前端就能用同一種方式處理錯誤。
type ErrorResponse struct {
	Error string `json:"error"`
}
