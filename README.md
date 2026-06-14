# Go Drink Project

這是一個飲料訂購 App 的 Go 後端教學範例。

目前版本可以使用 MySQL 儲存飲料與訂單資料。若沒有設定 `MYSQL_DSN`，server 會自動改用記憶體資料，方便教學與快速測試。

## 專案結構

```text
go-drinkproject/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handlers/
│   │   ├── drink_handler.go
│   │   ├── order_handler.go
│   │   └── response.go
│   ├── models/
│   │   └── models.go
│   ├── router/
│   │   └── router.go
│   └── store/
│       ├── memory_store.go
│       ├── mysql_store.go
│       └── store.go
├── go.mod
├── schema.sql
└── README.md
```

## 怎麼執行

先進入專案資料夾：

```bash
cd ~/Desktop/go-drinkproject
```

如果要使用 MySQL，先建立 database，例如：

```sql
CREATE DATABASE drink_order CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

接著匯入資料表與初始飲料資料：

```bash
mysql -u root -p drink_order < schema.sql
```

設定連線字串：

```bash
export MYSQL_DSN='root:你的密碼@tcp(127.0.0.1:3306)/drink_order?parseTime=true&charset=utf8mb4&loc=Local'
```

啟動 server：

```bash
go run ./cmd/server
```

若沒有設定 `MYSQL_DSN`，server 仍會使用原本的記憶體資料。

看到這行就代表成功：

```text
drink order API is running at http://localhost:8080
```

## 測試 API

健康檢查：

```bash
curl http://localhost:8080/health
```

取得飲料列表：

```bash
curl http://localhost:8080/api/drinks
```

取得單一飲料：

```bash
curl http://localhost:8080/api/drinks/1
```

建立訂單：

```bash
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer 你的登入token" \
  -d '{
    "customer_name": "Andy",
    "items": [
      {
        "drink_id": 1,
        "quantity": 2,
        "sweetness": "半糖",
        "ice_level": "少冰"
      }
    ]
  }'
```

取得訂單列表：

```bash
curl http://localhost:8080/api/orders
```

取得單一訂單：

```bash
curl http://localhost:8080/api/orders/1
```

訂單回應會包含 `order_no`，格式為 `ORD` + 年月日 + 當日流水號，例如：

```text
ORD202606140001
```

更新訂單狀態：

```bash
curl -X PATCH http://localhost:8080/api/orders/1/status \
  -H "Content-Type: application/json" \
  -d '{"status":"making"}'
```

可用狀態：

- `pending`
- `making`
- `finished`
- `canceled`

註冊會員：

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "0912345678",
    "name": "Andy",
    "password": "123456"
  }'
```

登入：

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "0912345678",
    "password": "123456"
  }'
```

取得目前登入會員資料：

```bash
curl http://localhost:8080/api/me \
  -H "Authorization: Bearer 你的登入token"
```

取得目前登入會員的訂單列表：

```bash
curl http://localhost:8080/api/me/orders \
  -H "Authorization: Bearer 你的登入token"
```

## 給 SwiftUI App 使用的 API

之後 iOS 可以先串這些 endpoint：

```text
GET    /api/drinks
GET    /api/drinks/{id}
POST   /api/auth/register
POST   /api/auth/login
GET    /api/me
GET    /api/me/orders
POST   /api/orders
GET    /api/orders
GET    /api/orders/{id}
PATCH  /api/orders/{id}/status
```

如果你用 iPhone 模擬器連本機後端，通常可以用：

```text
http://localhost:8080
```

如果你用真機測試，要把 `localhost` 換成你的 Mac 區網 IP。
