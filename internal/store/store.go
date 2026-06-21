package store

import "go-drinkproject/internal/models"

// Store 定義 handler 需要的資料操作。
//
// 你可以把 interface 想成「合約」：
// 只要某個 struct 擁有下面這些方法，它就可以被當成 Store 使用。
//
// 這樣 handler 不需要知道資料到底存在記憶體還是 MySQL。
// handler 只要呼叫 ListDrinks、CreateOrder 這些方法即可。
// 目前專案有兩個實作：
// 1. MemoryStore：資料存在記憶體，server 重開資料會消失。
// 2. MySQLStore：資料存在 MySQL，server 重開資料還會保留。
type Store interface {
	ListDrinks() []models.Drink
	GetDrink(id int) (models.Drink, bool)
	CreateUser(phone string, name string, passwordHash string) (models.User, error)
	GetUserByPhone(phone string) (models.User, string, error)
	GetUserByID(id int) (models.User, bool)
	GetAdminByEmail(email string) (models.Admin, string, error)
	GetAdminByID(id int) (models.Admin, error)
	UpdateAdminLastLogin(adminID int) error
	CreateOrder(userID int, req models.CreateOrderRequest) (models.Order, error)
	ListOrders() []models.Order
	ListOrdersByUserID(userID int) []models.Order
	GetOrder(id int) (models.Order, bool)
	UpdateOrderStatus(id int, status models.OrderStatus) (models.Order, error)
}
