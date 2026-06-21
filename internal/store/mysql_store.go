package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go-drinkproject/internal/models"

	"github.com/go-sql-driver/mysql"
)

// MySQLStore 使用 MySQL 保存飲料與訂單資料。
type MySQLStore struct {
	// *sql.DB 不是單一連線，而是 Go 管理的一個資料庫連線池。
	// 程式每次 Query/Exec 時，Go 會從連線池拿一條可用連線去使用。
	db *sql.DB
}

// NewMySQLStore 建立 MySQL 連線，並先 Ping 確認資料庫可用。
func NewMySQLStore(dsn string) (*MySQLStore, error) {
	// sql.Open 會根據 driver 名稱和 DSN 建立資料庫物件。
	// 第一個參數 "mysql" 來自上面的 go-sql-driver/mysql。
	// 第二個參數 dsn 會告訴 Go：帳號、密碼、MySQL 位址、database 名稱等資訊。
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// 下面三行是連線池設定。
	// MaxOpenConns：同時最多開幾條資料庫連線。
	// MaxIdleConns：閒置時最多保留幾條連線，避免每次都重新連線。
	// ConnMaxLifetime：一條連線最多可以活多久，時間到就會被換掉。
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	// sql.Open 不一定會馬上真的連到 MySQL。
	// Ping 會實際測試連線，所以帳密錯誤、database 不存在，通常會在這裡被發現。
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return &MySQLStore{db: db}, nil
}

func (s *MySQLStore) Close() error {
	// server 結束時關閉資料庫連線池。
	return s.db.Close()
}

func (s *MySQLStore) ListDrinks() []models.Drink {
	// Query 用來查詢「多筆資料」。
	// 這裡會從 drinks 表查出所有飲料。
	rows, err := s.db.Query(`
		SELECT id, name, description, price, image_url, category, is_available
		FROM drinks
		ORDER BY id
	`)
	if err != nil {
		return []models.Drink{}
	}

	// rows.Close 會釋放這次查詢佔用的資料庫資源。
	// defer 代表這個 function 結束前一定會執行。
	defer rows.Close()

	drinks := []models.Drink{}

	// rows.Next 會一列一列讀 MySQL 回傳的資料。
	// 每跑一次迴圈，就代表目前讀到一筆飲料資料。
	for rows.Next() {
		var drink models.Drink

		// Scan 會把 SQL 查到的欄位，依照 SELECT 的順序放進 Go struct。
		// 例如 id 放進 drink.ID，name 放進 drink.Name。
		// 這裡要傳指標，也就是 &drink.ID，Go 才能把值寫進去。
		if err := rows.Scan(
			&drink.ID,
			&drink.Name,
			&drink.Description,
			&drink.Price,
			&drink.ImageURL,
			&drink.Category,
			&drink.IsAvailable,
		); err != nil {
			return []models.Drink{}
		}

		// 把這一筆飲料放進 drinks slice，最後一起回傳給 handler。
		drinks = append(drinks, drink)
	}

	return drinks
}

func (s *MySQLStore) GetDrink(id int) (models.Drink, bool) {
	// 對外的 GetDrink 回傳 bool，讓 handler 可以很直覺地判斷有沒有找到。
	// 內部的 getDrink 會回傳 error，方便 MySQLStore 自己判斷更細的錯誤。
	drink, err := s.getDrink(id)
	if err != nil {
		return models.Drink{}, false
	}

	return drink, true
}

func (s *MySQLStore) CreateUser(phone string, name string, passwordHash string) (models.User, error) {
	result, err := s.db.Exec(`
		INSERT INTO users (phone, name, password_hash)
		VALUES (?, ?, ?)
	`, phone, name, passwordHash)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return models.User{}, ErrUserAlreadyExists
		}

		return models.User{}, err
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return models.User{}, err
	}

	user, ok := s.GetUserByID(int(userID))
	if !ok {
		return models.User{}, ErrUserNotFound
	}

	return user, nil
}

func (s *MySQLStore) GetUserByPhone(phone string) (models.User, string, error) {
	var user models.User
	var passwordHash string

	err := s.db.QueryRow(`
		SELECT id, phone, name, password_hash
		FROM users
		WHERE phone = ?
	`, phone).Scan(&user.ID, &user.Phone, &user.Name, &passwordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, "", ErrUserNotFound
	}
	if err != nil {
		return models.User{}, "", err
	}

	return user, passwordHash, nil
}

func (s *MySQLStore) GetUserByID(id int) (models.User, bool) {
	var user models.User

	err := s.db.QueryRow(`
		SELECT id, phone, name
		FROM users
		WHERE id = ?
	`, id).Scan(&user.ID, &user.Phone, &user.Name)
	if err != nil {
		return models.User{}, false
	}

	return user, true
}

func (s *MySQLStore) GetAdminByEmail(email string) (models.Admin, string, error) {
	var admin models.Admin
	var passwordHash string

	err := s.db.QueryRow(`
		SELECT id, name, email, password_hash, status
		FROM admins
		WHERE email = ?
	`, email).Scan(&admin.ID, &admin.Name, &admin.Email, &passwordHash, &admin.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Admin{}, "", ErrAdminNotFound
	}
	if err != nil {
		return models.Admin{}, "", err
	}
	if admin.Status != "active" {
		return models.Admin{}, "", ErrAdminInactive
	}

	roles, err := s.listAdminRoles(admin.ID)
	if err != nil {
		return models.Admin{}, "", err
	}
	admin.Roles = roles

	return admin, passwordHash, nil
}

func (s *MySQLStore) GetAdminByID(id int) (models.Admin, error) {
	var admin models.Admin

	err := s.db.QueryRow(`
		SELECT id, name, email, status
		FROM admins
		WHERE id = ?
	`, id).Scan(&admin.ID, &admin.Name, &admin.Email, &admin.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Admin{}, ErrAdminNotFound
	}
	if err != nil {
		return models.Admin{}, err
	}
	if admin.Status != "active" {
		return models.Admin{}, ErrAdminInactive
	}

	roles, err := s.listAdminRoles(admin.ID)
	if err != nil {
		return models.Admin{}, err
	}
	admin.Roles = roles

	return admin, nil
}

func (s *MySQLStore) UpdateAdminLastLogin(adminID int) error {
	_, err := s.db.Exec(`
		UPDATE admins
		SET last_login_at = NOW()
		WHERE id = ?
	`, adminID)
	return err
}

func (s *MySQLStore) CreateOrder(userID int, req models.CreateOrderRequest) (models.Order, error) {
	// 建立訂單會寫入兩張表：
	// 1. orders：訂單主檔。
	// 2. order_items：訂單明細。
	//
	// 所以這裡使用 transaction，確保「全部成功才正式寫入」。
	// 如果中間任一步失敗，就會 rollback，避免只寫了一半資料。
	tx, err := s.db.Begin()
	if err != nil {
		return models.Order{}, err
	}

	// defer Rollback 是保險機制。
	// 如果後面 Commit 成功，Rollback 會沒有作用。
	// 如果中途 return error，Rollback 會取消這次 transaction。
	defer tx.Rollback()

	orderItems := make([]models.OrderItem, 0, len(req.Items))
	totalPrice := 0
	user, ok := s.GetUserByID(userID)
	if !ok {
		return models.Order{}, ErrUserNotFound
	}

	for _, item := range req.Items {
		// 用 transaction 查飲料，確保建立訂單過程都在同一個資料庫交易裡。
		drink, err := getDrinkTx(tx, item.DrinkID)
		if err != nil || !drink.IsAvailable {
			return models.Order{}, ErrDrinkNotFound
		}

		// 價格一定由後端根據資料庫的飲料價格計算。
		// 不相信前端傳來的價格，避免使用者竄改前端資料。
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

	// Exec 用來執行 INSERT、UPDATE、DELETE 這類不需要回傳多筆 rows 的 SQL。
	// 問號 ? 是參數佔位符，Go driver 會安全地把後面的值帶進 SQL。
	// 這樣比自己組字串安全，可以避免 SQL injection。
	orderNo, err := nextOrderNoTx(tx, time.Now())
	if err != nil {
		return models.Order{}, err
	}
	result, err := tx.Exec(`
		INSERT INTO orders (order_no, customer_name, phone, total_price, status, user_id)
		VALUES (?, ?, ?, ?, ?, ?)
	`, orderNo, req.CustomerName, user.Phone, totalPrice, models.OrderStatusPending, user.ID)
	if err != nil {
		return models.Order{}, err
	}

	// orders.id 是 AUTO_INCREMENT，所以新增後可以用 LastInsertId 取得剛建立的訂單 ID。
	// 接著 order_items 需要這個 orderID 來知道自己屬於哪一張訂單。
	orderID, err := result.LastInsertId()
	if err != nil {
		return models.Order{}, err
	}

	for _, item := range orderItems {
		// 每個品項都寫入 order_items。
		// 如果一張訂單有三種飲料，這裡就會 INSERT 三筆 order_items。
		_, err := tx.Exec(`
			INSERT INTO order_items
				(order_id, drink_id, drink_name, quantity, sweetness, ice_level, unit_price, subtotal)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, orderID, item.DrinkID, item.DrinkName, item.Quantity, item.Sweetness, item.IceLevel, item.UnitPrice, item.Subtotal)
		if err != nil {
			return models.Order{}, err
		}
	}

	// Commit 代表整個 transaction 成功，MySQL 會正式保存 orders 和 order_items。
	if err := tx.Commit(); err != nil {
		return models.Order{}, err
	}

	// 建立成功後，再查一次完整訂單回傳。
	// 這樣 response 會包含 MySQL 產生的 id、created_at，以及所有 items。
	order, ok := s.GetOrder(int(orderID))
	if !ok {
		return models.Order{}, fmt.Errorf("created order %d but failed to read it", orderID)
	}

	return order, nil
}

func (s *MySQLStore) ListOrders() []models.Order {
	// 先查訂單主檔 orders。
	// ORDER BY id DESC 代表新訂單排在前面。
	rows, err := s.db.Query(`
		SELECT id, order_no, customer_name, phone, total_price, status, created_at
		FROM orders
		ORDER BY id DESC
	`)
	if err != nil {
		return []models.Order{}
	}
	defer rows.Close()

	orders := []models.Order{}
	for rows.Next() {
		var order models.Order

		// 先把 orders 表的一列資料掃進 Order struct。
		if err := rows.Scan(
			&order.ID,
			&order.OrderNo,
			&order.CustomerName,
			&order.Phone,
			&order.TotalPrice,
			&order.Status,
			&order.CreatedAt,
		); err != nil {
			return []models.Order{}
		}

		// 訂單明細放在 order_items 表，所以每張訂單還要再查它的 items。
		items, err := s.listOrderItems(order.ID)
		if err != nil {
			return []models.Order{}
		}
		order.Items = items
		orders = append(orders, order)
	}

	return orders
}

func (s *MySQLStore) ListOrdersByUserID(userID int) []models.Order {
	rows, err := s.db.Query(`
		SELECT id, order_no, user_id, customer_name, phone, total_price, status, created_at
		FROM orders
		WHERE user_id = ?
		ORDER BY id DESC
	`, userID)
	if err != nil {
		return []models.Order{}
	}
	defer rows.Close()

	orders := []models.Order{}
	for rows.Next() {
		var order models.Order

		if err := rows.Scan(
			&order.ID,
			&order.OrderNo,
			&order.UserID,
			&order.CustomerName,
			&order.Phone,
			&order.TotalPrice,
			&order.Status,
			&order.CreatedAt,
		); err != nil {
			return []models.Order{}
		}

		items, err := s.listOrderItems(order.ID)
		if err != nil {
			return []models.Order{}
		}
		order.Items = items
		orders = append(orders, order)
	}

	return orders
}

func (s *MySQLStore) GetOrder(id int) (models.Order, bool) {
	var order models.Order

	// QueryRow 用來查「預期最多一筆」的資料。
	// 例如用訂單 ID 查單一訂單。
	err := s.db.QueryRow(`
		SELECT id, order_no, customer_name, phone, total_price, status, created_at
		FROM orders
		WHERE id = ?
	`, id).Scan(
		&order.ID,
		&order.OrderNo,
		&order.CustomerName,
		&order.Phone,
		&order.TotalPrice,
		&order.Status,
		&order.CreatedAt,
	)

	// sql.ErrNoRows 是 database/sql 代表「查不到資料」的標準錯誤。
	// 這裡轉成 false，讓 handler 可以回傳 404。
	if errors.Is(err, sql.ErrNoRows) {
		return models.Order{}, false
	}
	if err != nil {
		return models.Order{}, false
	}

	// 查到訂單主檔後，再查同一張訂單底下的所有明細。
	items, err := s.listOrderItems(order.ID)
	if err != nil {
		return models.Order{}, false
	}
	order.Items = items

	return order, true
}

func (s *MySQLStore) UpdateOrderStatus(id int, status models.OrderStatus) (models.Order, error) {
	// 更新訂單狀態時使用 Exec，因為 UPDATE 不需要回傳 rows。
	result, err := s.db.Exec(`
		UPDATE orders
		SET status = ?
		WHERE id = ?
	`, status, id)
	if err != nil {
		return models.Order{}, err
	}

	// RowsAffected 會告訴我們這次 UPDATE 影響了幾筆資料。
	// 如果是 0，代表這個 id 的訂單不存在。
	affected, err := result.RowsAffected()
	if err != nil {
		return models.Order{}, err
	}
	if affected == 0 {
		return models.Order{}, ErrOrderNotFound
	}

	// 更新成功後查回完整訂單，讓 API response 顯示最新狀態。
	order, ok := s.GetOrder(id)
	if !ok {
		return models.Order{}, ErrOrderNotFound
	}

	return order, nil
}

func (s *MySQLStore) getDrink(id int) (models.Drink, error) {
	// QueryRow 查單一飲料。
	// WHERE id = ? 中的 ? 會由後面的 id 代入。
	return scanDrink(s.db.QueryRow(`
		SELECT id, name, description, price, image_url, category, is_available
		FROM drinks
		WHERE id = ?
	`, id))
}

func getDrinkTx(tx *sql.Tx, id int) (models.Drink, error) {
	// 這個版本使用 tx.QueryRow，而不是 db.QueryRow。
	// 代表它會在 CreateOrder 的同一個 transaction 裡查飲料。
	return scanDrink(tx.QueryRow(`
		SELECT id, name, description, price, image_url, category, is_available
		FROM drinks
		WHERE id = ?
	`, id))
}

func scanDrink(row interface {
	Scan(dest ...any) error
}) (models.Drink, error) {
	var drink models.Drink

	// scanDrink 把「掃描飲料欄位」這件事集中在一起。
	// getDrink 和 getDrinkTx 都能共用，避免同樣的 Scan 程式碼寫兩次。
	err := row.Scan(
		&drink.ID,
		&drink.Name,
		&drink.Description,
		&drink.Price,
		&drink.ImageURL,
		&drink.Category,
		&drink.IsAvailable,
	)

	// 查不到飲料時，把 sql.ErrNoRows 轉成專案自己的 ErrDrinkNotFound。
	// handler 之後就不用知道 database/sql 的細節。
	if errors.Is(err, sql.ErrNoRows) {
		return models.Drink{}, ErrDrinkNotFound
	}
	if err != nil {
		return models.Drink{}, err
	}

	return drink, nil
}

func (s *MySQLStore) listOrderItems(orderID int) ([]models.OrderItem, error) {
	// 根據 order_id 查出某張訂單底下的所有品項。
	rows, err := s.db.Query(`
		SELECT drink_id, drink_name, quantity, sweetness, ice_level, unit_price, subtotal
		FROM order_items
		WHERE order_id = ?
		ORDER BY id
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []models.OrderItem{}
	for rows.Next() {
		var item models.OrderItem

		// 把每一筆 order_items 資料轉成 Go 的 OrderItem struct。
		if err := rows.Scan(
			&item.DrinkID,
			&item.DrinkName,
			&item.Quantity,
			&item.Sweetness,
			&item.IceLevel,
			&item.UnitPrice,
			&item.Subtotal,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (s *MySQLStore) listAdminRoles(adminID int) ([]string, error) {
	rows, err := s.db.Query(`
		SELECT r.code
		FROM roles r
		INNER JOIN admin_roles ar ON ar.role_id = r.id
		WHERE ar.admin_id = ?
		ORDER BY r.id
	`, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := []string{}
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	return roles, rows.Err()
}

func nextOrderNoTx(tx *sql.Tx, now time.Time) (string, error) {
	prefix := "ORD" + now.Format("20060102")

	var lastOrderNo string
	err := tx.QueryRow(`
		SELECT order_no
		FROM orders
		WHERE order_no LIKE ?
		ORDER BY order_no DESC
		LIMIT 1
		FOR UPDATE
	`, prefix+"%").Scan(&lastOrderNo)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Sprintf("%s%04d", prefix, 1), nil
	}
	if err != nil {
		return "", err
	}

	seqText := strings.TrimPrefix(lastOrderNo, prefix)
	seq, err := strconv.Atoi(seqText)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s%04d", prefix, seq+1), nil
}

// NormalizeDSN 會幫 DSN 補上 parseTime=true，讓 MySQL DATETIME/TIMESTAMP 能被掃進 time.Time。
func NormalizeDSN(dsn string) string {
	// 如果使用者已經在 MYSQL_DSN 裡寫 parseTime，就不要重複加。
	if strings.Contains(dsn, "parseTime=") {
		return dsn
	}

	// DSN 如果已經有 ?charset=utf8mb4，就要用 &parseTime=true 接在後面。
	// DSN 如果完全沒有參數，就用 ?parseTime=true。
	separator := "?"
	if strings.Contains(dsn, "?") {
		separator = "&"
	}

	return dsn + separator + "parseTime=true"
}
