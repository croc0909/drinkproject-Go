package store

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"go-drinkproject/internal/models"
)

// store 層會用這些錯誤告訴 handler 發生什麼問題。
// handler 再根據錯誤種類決定要回傳 400、404 或 500。
var (
	ErrDrinkNotFound     = errors.New("drink not found")
	ErrOrderNotFound     = errors.New("order not found")
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrAdminNotFound     = errors.New("admin not found")
	ErrAdminInactive     = errors.New("admin inactive")
)

type memoryUser struct {
	User         models.User
	PasswordHash string
}

type memoryAdmin struct {
	Admin        models.Admin
	PasswordHash string
}

// MemoryStore 是目前專案的「記憶體資料庫」。
// 它把飲料和訂單存在 slice 裡，不需要安裝真正的資料庫就能先練習 API 流程。
type MemoryStore struct {
	// mu 是讀寫鎖，避免多個 request 同時讀寫資料時發生資料競爭。
	mu          sync.RWMutex
	drinks      []models.Drink
	users       []memoryUser
	admins      []memoryAdmin
	orders      []models.Order
	nextUserID  int
	nextOrderID int
}

// NewMemoryStore 建立一個新的 MemoryStore，並放入預設飲料資料。
// main.go 啟動 server 時會呼叫這個 function。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextUserID:  1,
		nextOrderID: 1,
		drinks: []models.Drink{
			{
				ID:          1,
				Name:        "珍珠奶茶",
				Description: "經典奶茶加上 Q 彈珍珠",
				Price:       60,
				ImageURL:    "https://example.com/bubble-milk-tea.jpg",
				Category:    "人氣",
				IsAvailable: true,
			},
			{
				ID:          2,
				Name:        "四季春青茶",
				Description: "清爽茶香，適合少糖少冰",
				Price:       35,
				ImageURL:    "https://example.com/green-tea.jpg",
				Category:    "茶飲",
				IsAvailable: true,
			},
			{
				ID:          3,
				Name:        "檸檬紅茶",
				Description: "酸甜檸檬搭配紅茶",
				Price:       45,
				ImageURL:    "https://example.com/lemon-black-tea.jpg",
				Category:    "特調",
				IsAvailable: true,
			},
		},
	}
}

// ListDrinks 回傳所有飲料資料。
// 這裡會複製一份 drinks 再回傳，避免外部程式直接改到 store 內部資料。
func (s *MemoryStore) ListDrinks() []models.Drink {
	s.mu.RLock()
	defer s.mu.RUnlock()

	drinks := make([]models.Drink, len(s.drinks))
	copy(drinks, s.drinks)
	return drinks
}

// GetDrink 根據飲料 ID 查詢單一飲料。
// 第二個回傳值 bool 代表有沒有找到：true 是有找到，false 是找不到。
func (s *MemoryStore) GetDrink(id int) (models.Drink, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, drink := range s.drinks {
		if drink.ID == id {
			return drink, true
		}
	}

	return models.Drink{}, false
}

func (s *MemoryStore) CreateUser(phone string, name string, passwordHash string) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, user := range s.users {
		if user.User.Phone == phone {
			return models.User{}, ErrUserAlreadyExists
		}
	}

	user := models.User{
		ID:    s.nextUserID,
		Phone: phone,
		Name:  name,
	}
	s.nextUserID++

	s.users = append(s.users, memoryUser{
		User:         user,
		PasswordHash: passwordHash,
	})

	return user, nil
}

func (s *MemoryStore) GetUserByPhone(phone string) (models.User, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, user := range s.users {
		if user.User.Phone == phone {
			return user.User, user.PasswordHash, nil
		}
	}

	return models.User{}, "", ErrUserNotFound
}

func (s *MemoryStore) GetUserByID(id int) (models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, user := range s.users {
		if user.User.ID == id {
			return user.User, true
		}
	}

	return models.User{}, false
}

func (s *MemoryStore) GetAdminByEmail(email string) (models.Admin, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, admin := range s.admins {
		if admin.Admin.Email == email {
			if admin.Admin.Status != "active" {
				return models.Admin{}, "", ErrAdminInactive
			}
			return admin.Admin, admin.PasswordHash, nil
		}
	}

	return models.Admin{}, "", ErrAdminNotFound
}

func (s *MemoryStore) GetAdminByID(id int) (models.Admin, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, admin := range s.admins {
		if admin.Admin.ID == id {
			if admin.Admin.Status != "active" {
				return models.Admin{}, ErrAdminInactive
			}
			return admin.Admin, nil
		}
	}

	return models.Admin{}, ErrAdminNotFound
}

func (s *MemoryStore) UpdateAdminLastLogin(adminID int) error {
	return nil
}

// CreateOrder 建立一張新訂單。
// 它會根據前端送來的 drink_id 找到飲料、計算小計與總價，最後把訂單存進 memory store。
func (s *MemoryStore) CreateOrder(userID int, req models.CreateOrderRequest) (models.Order, error) {
	// 建立訂單會修改 orders 和 nextOrderID，所以要使用寫鎖。
	s.mu.Lock()
	defer s.mu.Unlock()

	// 預先建立訂單品項 slice，容量設定成 req.Items 的長度可以減少記憶體重新配置。
	orderItems := make([]models.OrderItem, 0, len(req.Items))
	totalPrice := 0
	userPhone := ""

	for _, user := range s.users {
		if user.User.ID == userID {
			userPhone = user.User.Phone
			break
		}
	}
	if userPhone == "" {
		return models.Order{}, ErrUserNotFound
	}

	for _, item := range req.Items {
		// 用前端傳來的 drink_id 找飲料。
		// 如果飲料不存在或目前不可販售，就不允許建立訂單。
		drink, ok := s.findDrinkLocked(item.DrinkID)
		if !ok || !drink.IsAvailable {
			return models.Order{}, ErrDrinkNotFound
		}

		// 價格由後端計算，不相信前端傳來的價格，這樣比較安全。
		subtotal := drink.Price * item.Quantity
		totalPrice += subtotal

		orderItems = append(orderItems, models.OrderItem{
			DrinkID:   drink.ID,
			DrinkName: drink.Name,
			Quantity:  item.Quantity,
			Sweetness: item.Sweetness,
			IceLevel:  item.IceLevel,
			UnitPrice: drink.Price,
			Subtotal:  subtotal,
		})
	}

	// 組出完整訂單資料。
	// 新訂單預設狀態是 pending，代表已建立但尚未開始製作。
	now := time.Now()
	order := models.Order{
		ID:           s.nextOrderID,
		OrderNo:      s.nextOrderNoLocked(now),
		UserID:       userID,
		CustomerName: req.CustomerName,
		Phone:        userPhone,
		Items:        orderItems,
		TotalPrice:   totalPrice,
		Status:       models.OrderStatusPending,
		CreatedAt:    now,
	}

	// 下一張訂單要使用新的 ID。
	s.nextOrderID++

	// 把新訂單存到記憶體裡。
	s.orders = append(s.orders, order)

	return order, nil
}

// ListOrders 回傳所有訂單。
// 這個 API 比較像店家後台會使用的功能。
func (s *MemoryStore) ListOrders() []models.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orders := make([]models.Order, len(s.orders))
	copy(orders, s.orders)
	return orders
}

// ListOrdersByUserID 回傳指定使用者的所有訂單。
func (s *MemoryStore) ListOrdersByUserID(userID int) []models.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orders := []models.Order{}
	for _, order := range s.orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}

	return orders
}

// GetOrder 根據訂單 ID 查詢單一訂單。
// 找不到時會回傳空的 Order 和 false。
func (s *MemoryStore) GetOrder(id int) (models.Order, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, order := range s.orders {
		if order.ID == id {
			return order, true
		}
	}

	return models.Order{}, false
}

// UpdateOrderStatus 更新指定訂單的狀態。
// 例如把 pending 改成 making，或把 making 改成 finished。
func (s *MemoryStore) UpdateOrderStatus(id int, status models.OrderStatus) (models.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index, order := range s.orders {
		if order.ID == id {
			s.orders[index].Status = status
			return s.orders[index], nil
		}
	}

	return models.Order{}, ErrOrderNotFound
}

// findDrinkLocked 在 drinks 裡尋找指定 ID 的飲料。
// 這個 function 名稱有 Locked，是提醒呼叫它之前外層已經先加鎖。
func (s *MemoryStore) findDrinkLocked(id int) (models.Drink, bool) {
	for _, drink := range s.drinks {
		if drink.ID == id {
			return drink, true
		}
	}

	return models.Drink{}, false
}

func (s *MemoryStore) nextOrderNoLocked(now time.Time) string {
	prefix := "ORD" + now.Format("20060102")
	nextSeq := 1

	for _, order := range s.orders {
		if !strings.HasPrefix(order.OrderNo, prefix) {
			continue
		}

		seqText := strings.TrimPrefix(order.OrderNo, prefix)
		seq, err := strconv.Atoi(seqText)
		if err == nil && seq >= nextSeq {
			nextSeq = seq + 1
		}
	}

	return fmt.Sprintf("%s%04d", prefix, nextSeq)
}
