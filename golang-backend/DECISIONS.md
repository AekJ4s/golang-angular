# Architecture Decisions

บันทึกการตัดสินใจเลือกเทคโนโลยีสำหรับ Golang Web Application นี้
อัปเดตทุกครั้งที่มีการเลือกส่วนประกอบใหม่

---

## 1. Web Framework

### ตัวเลือก

| Framework | ข้อดี | ข้อเสีย |
|-----------|-------|---------|
| **Gin** | ยอดนิยมสูงสุด, หา tutorial ง่าย, middleware เยอะ, เสถียร | เร็วรองจาก Fiber เล็กน้อย, API บางจุดไม่ consistent |
| **Fiber** | เร็วที่สุด, API คล้าย Express.js | ไม่ compatible กับ net/http library บางตัว, community เล็กกว่า |
| **Echo** | สมดุลดี, error handling ดี, รองรับ net/http เต็มที่ | หา tutorial ยากกว่า Gin เล็กน้อย |
| **Chi** | เบาที่สุด, compatible ทุก library, ควบคุมได้เต็มที่ | ไม่มี built-in helper เยอะ, เขียนเองมากกว่า |
| **net/http** | ไม่ต้องติดตั้งเพิ่ม, เข้าใจพื้นฐาน Go ลึก | เขียนเยอะมาก, ไม่เหมาะ production จริงๆ |

### ที่เลือก
> **Gin**

---

## 2. โครงสร้างสถาปัตยกรรม (Project Structure)

### ตัวเลือก

| โครงสร้าง | ข้อดี | ข้อเสีย |
|-----------|-------|---------|
| **Simple Layered** | คุ้นเคยจาก .NET MVC, อ่านง่าย, เหมาะ project เล็ก | ขยายยากถ้า project ใหญ่มากๆ |
| **Clean Architecture** | ขยายง่าย, แยก concern ชัดเจน | ซับซ้อนเกินสำหรับ project เล็ก, ใช้เวลา setup นาน |
| **Hexagonal (Ports & Adapters)** | ยืดหยุ่นสูง, เปลี่ยน database/transport ได้โดยไม่แตะ logic | overkill สำหรับ project เล็ก, ใช้เวลา setup นานมาก |
| **Flat** | เร็วที่สุด | รก, อ่านยาก, ไม่ดูเป็น professional |

### โครงสร้างที่จะใช้
```
golang-backend/
├── main.go
├── config/
├── internal/
│   ├── handler/      ← รับ HTTP request (เหมือน Controller)
│   ├── service/      ← logic ทางธุรกิจ
│   ├── repository/   ← ติดต่อ database
│   └── model/        ← โครงสร้างข้อมูล (entity/dto)
└── middleware/       ← JWT, logging ฯลฯ
```

### ที่เลือก
> **Simple Layered**

---

## 3. Database

### ที่เลือก
> **SQL Server** (กำหนดโดยบริษัท)

---

## 4. ORM / Database Library

### ตัวเลือก

| Library | ข้อดี | ข้อเสีย |
|---------|-------|---------|
| **GORM** | ยอดนิยมสูงสุด, คล้าย Entity Framework, SQL Server รองรับ, เขียนน้อย | magic เยอะ อาจ debug ยากบางกรณี, query ซับซ้อนต้องใช้ Raw SQL อยู่ดี |
| **sqlx** | เบา, ควบคุมได้เต็มที่, ต่อยอดจาก standard library | ยังต้องเขียน SQL เองทุกอย่าง |
| **sqlc** | type-safe, generate Go code จาก SQL | ต้องเขียน SQL เองก่อนแล้ว generate, learning curve ต่างออกไป |
| **ent** | คล้าย EF มาก, schema เป็น code-first | setup ซับซ้อนกว่า GORM, community เล็กกว่า |

### ที่เลือก
> **GORM** (พร้อม driver `gorm.io/driver/sqlserver`)

---

## 5. JWT Library

### ตัวเลือก

| Library | ข้อดี | ข้อเสีย |
|---------|-------|---------|
| **golang-jwt/jwt v5** | ยอดนิยมสูงสุด, API เรียบง่าย, เอกสารเยอะ, actively maintained | ทำได้แค่ JWT ไม่รองรับ JWE (encrypted token) |
| **lestrrat-go/jwx** | ครบที่สุด รองรับ JWK, JWE, JWS | ซับซ้อนเกินสำหรับ project นี้ |
| **cristalhq/jwt** | เบามาก | community เล็ก, เอกสารน้อย |

### ที่เลือก
> **golang-jwt/jwt v5**

### หมายเหตุ
- Access Token หมดอายุสั้น (เช่น 15 นาที)
- Refresh Token หมดอายุยาว (เช่น 7 วัน) เก็บลง DB

---

## 6. Password Hashing

### ตัวเลือก

| Library | ข้อดี | ข้อเสีย |
|---------|-------|---------|
| **bcrypt** | มาตรฐาน industry, ใช้ง่าย, ใส่ salt อัตโนมัติ, อยู่ใน golang.org/x/crypto | ช้ากว่า Argon2 เล็กน้อย (แต่ช้าคือของดีสำหรับ password) |
| **argon2** | ปลอดภัยกว่า bcrypt, ทันสมัยกว่า | config ซับซ้อนกว่า, คนไม่คุ้นเท่า bcrypt |
| **scrypt** | ปลอดภัยดี | config ยาก, ไม่ค่อยนิยม |

### ที่เลือก
> **bcrypt** (`golang.org/x/crypto/bcrypt`)

### หมายเหตุ
- ห้ามใช้ Base64 หรือ Encryption สำหรับ password เพราะย้อนกลับได้
- bcrypt ใส่ salt อัตโนมัติ ทำให้ hash ออกมาต่างกันทุกครั้งแม้ password เดียวกัน

---

## 7. Configuration Management

### ตัวเลือก

| Library | ข้อดี | ข้อเสีย |
|---------|-------|---------|
| **godotenv** | ง่ายมาก, โหลด .env เข้า env vars, คุ้นเคยกับ appsettings.json | ไม่มี validation, feature น้อย |
| **viper** | ครบมาก รองรับ JSON/YAML/ENV/remote config | overkill สำหรับ project เล็ก |
| **os.Getenv** (built-in) | ไม่ต้องติดตั้งอะไร | ต้อง set env vars เองทุกครั้งที่ run |
| **cleanenv** | อ่าน .env แล้ว validate struct อัตโนมัติ | คนรู้จักน้อยกว่า |

### ที่เลือก
> **godotenv** (`github.com/joho/godotenv`)

### หมายเหตุ
- เพิ่ม `.env` ใน `.gitignore` เสมอเพื่อป้องกัน secret หลุด GitHub
- สร้าง `.env.example` ไว้แทนเพื่อให้คนอื่นรู้ว่าต้องมี key อะไรบ้าง

---

## 20. Docker

### ตัวเลือก

| วิธี | ข้อดี | ข้อเสีย |
|-----|-------|---------|
| **Dockerfile + docker-compose** | run ทุกอย่างคำสั่งเดียว, บริษัทประทับใจ, ไม่ต้องติดตั้งอะไรเพิ่ม | ต้องเรียนรู้ Docker เพิ่ม |
| **Dockerfile อย่างเดียว** | ง่ายกว่า | ยังต้องติดตั้ง SQL Server + Redis บนเครื่องเอง |
| **ไม่มี Docker** | เร็วที่สุด | พลาดโอกาสสร้างความประทับใจ |

### ที่เลือก
> **Dockerfile + docker-compose.yml**

### Services ใน docker-compose
- `app` — Go application
- `sqlserver` — Microsoft SQL Server
- `redis` — Redis

---

## 19. Error Handling Pattern

### ตัวเลือก

| วิธี | ข้อดี | ข้อเสีย |
|-----|-------|---------|
| **Custom Error Types** | แยกประเภท error ได้ชัด, handler รู้ว่าต้อง return status อะไร | เขียน error type เพิ่มนิดหน่อย |
| **Standard errors เฉยๆ** | เขียนง่ายที่สุด | แยกประเภทไม่ได้, message อาจไม่ชัด |
| **pkg/errors library** | stack trace ละเอียด | overkill สำหรับ project นี้ |

### ที่เลือก
> **Custom Error Types + fmt.Errorf wrapping**

### รูปแบบ
```go
// กำหนดใน package แยก เช่น internal/errors/errors.go
var (
    ErrUserNotFound      = errors.New("ไม่พบ user")
    ErrUsernameExists    = errors.New("username นี้มีอยู่แล้ว")
    ErrInvalidCredential = errors.New("username หรือ password ไม่ถูกต้อง")
)
```

---

## 18. Interface Strategy

### ตัวเลือก

| วิธี | ข้อดี | ข้อเสีย |
|-----|-------|---------|
| **Interface ทุก Layer** | mock ได้ทุกชั้น, test ง่าย, คล้าย .NET IRepository | เขียน code เพิ่มนิดหน่อย |
| **Interface แค่ Repository** | mock DB ได้, เขียนน้อยกว่า | test Service โดย mock Service ไม่ได้ |
| **ไม่มี Interface เลย** | เขียนน้อยที่สุด | test ต้องต่อ DB จริงทุกครั้ง |

### ที่เลือก
> **Interface ทุก Layer** (Repository และ Service)

### รูปแบบ
```go
type UserRepositoryInterface interface { ... }
type UserServiceInterface    interface { ... }

// ของจริง implement interface
type UserRepository struct { ... }
type UserService    struct { ... }
```

---

## 17. Dependency Injection

### ตัวเลือก

| วิธี | ข้อดี | ข้อเสีย |
|-----|-------|---------|
| **Manual Constructor Injection** | idiomatic Go, ชัดเจน, ไม่ต้องติดตั้งอะไร | เขียน wire up ใน main.go เองนิดหน่อย |
| **Wire** (Google) | คล้าย .NET DI, generate code ให้ | overkill สำหรับ project เล็ก, ต้องเรียนรู้เพิ่ม |
| **dig** (Uber) | runtime DI คล้าย .NET มากที่สุด | magic เยอะ, debug ยาก, overkill |

### ที่เลือก
> **Manual Constructor Injection**

### รูปแบบใน main.go
```go
userRepo    := repository.NewUserRepository(db)
userService := service.NewUserService(userRepo)
userHandler := handler.NewUserHandler(userService)
```

---

## 16. API Documentation

### ตัวเลือก

| วิธี | ข้อดี | ข้อเสีย |
|-----|-------|---------|
| **swaggo/swag** | ยอดนิยมสูงสุดใน Go, integrate กับ Gin ได้ง่าย, generate จาก annotation | ต้องเพิ่ม annotation ในโค้ด, run `swag init` ทุกครั้งที่แก้ |
| **ไม่มี Swagger** | เร็วกว่า ไม่ต้องเขียน annotation | บริษัทต้องใช้ Postman เองซึ่งไม่สะดวก |

### ที่เลือก
> **swaggo/swag** (`github.com/swaggo/swag` + `github.com/swaggo/gin-swagger`)

### หมายเหตุ
- เข้าถึงได้ที่ `http://localhost:8080/swagger/index.html`
- run `swag init` ทุกครั้งที่แก้ annotation

---

## 15. API Versioning

### ตัวเลือก

| วิธี | ข้อดี | ข้อเสีย |
|-----|-------|---------|
| **ใส่ `/api/v1/`** | ดูเป็น professional, แสดงว่ารู้ best practice | - |
| **ใส่แค่ `/api/`** | เรียบง่ายกว่า | ถ้าเพิ่ม v2 ในอนาคตแก้ยาก |
| **ไม่ใส่เลย** | เรียบง่ายที่สุด | ไม่ค่อยเป็น convention สำหรับ REST API |

### ที่เลือก
> **`/api/v1/`** prefix ทุก endpoint

### Endpoints
```
POST  /api/v1/auth/register
POST  /api/v1/auth/login
POST  /api/v1/auth/refresh
```

---

## 14. Testing

### ตัวเลือก

| วิธี | ข้อดี | ข้อเสีย |
|-----|-------|---------|
| **built-in testing + testify** | built-in อยู่ใน Go แล้ว, testify ช่วยให้ assertion อ่านง่าย, ยอดนิยมสูงสุด | ต้องติดตั้ง testify เพิ่ม |
| **built-in testing อย่างเดียว** | ไม่ต้องติดตั้งอะไร | assertion เขียนยาวกว่า อ่านยากกว่า |
| **ไม่เขียน test** | เร็วที่สุด | พลาดโอกาสสร้างความประทับใจ |

### ที่เลือก
> **built-in testing + testify** (`github.com/stretchr/testify`)

### หมายเหตุ
- เขียน test เฉพาะ service layer (business logic) เช่น register, login
- ไม่จำเป็นต้อง test ทุก function

---

## 13. Refresh Token Storage

### ตัวเลือก

| วิธี | ข้อดี | ข้อเสีย |
|-----|-------|---------|
| **SQL Server (DB table)** | ไม่ต้อง infrastructure เพิ่ม, revoke ได้, เข้าใจง่าย | ช้ากว่า Redis เล็กน้อย |
| **Redis** | เร็วมาก, หมดอายุอัตโนมัติ | ต้องติดตั้ง Redis เพิ่ม |
| **ไม่เก็บเลย (stateless)** | ไม่มี DB overhead | logout แล้ว token ยังใช้ได้จนหมดอายุ, revoke ไม่ได้ |

### ที่เลือก
> **Redis** (`github.com/redis/go-redis/v9`)

### หมายเหตุ
- ต้องติดตั้ง Redis บนเครื่องแยกต่างหาก
- Refresh Token จะหมดอายุอัตโนมัติใน Redis โดยไม่ต้องลบเอง
- เพิ่ม Redis connection string ใน `.env`

---

## 12. CORS

### ตัวเลือก

| วิธี | ข้อดี | ข้อเสีย |
|-----|-------|---------|
| **gin-contrib/cors** | official ของ Gin, ตั้งค่าง่าย, ยืดหยุ่น | ต้องติดตั้งเพิ่ม |
| **เขียน middleware เอง** | ไม่ต้องติดตั้งอะไร | เขียนเองเยอะ เสี่ยงตกหล่น header |

### ที่เลือก
> **gin-contrib/cors**

### หมายเหตุ
- ตอน dev ตั้ง `AllowOrigins: ["*"]` ไปก่อน
- พอรู้ port frontend แล้วแก้ใน `.env` ได้เลย

---

## 11. Database Migration

### ตัวเลือก

| วิธี | ข้อดี | ข้อเสีย |
|-----|-------|---------|
| **GORM AutoMigrate** | ง่ายมาก, สร้าง table จาก struct อัตโนมัติ, คล้าย EF Code-First | ควบคุม SQL ได้น้อย, ไม่เหมาะ production จริงๆ |
| **golang-migrate** | จัดการ migration เป็น version เหมือน EF migrations เต็มตัว | setup ซับซ้อนกว่า, overkill สำหรับ project นี้ |
| **Manual SQL Script** | ควบคุมได้เต็มที่ | เขียนเองทุกอย่าง, เสียเวลา |

### ที่เลือก
> **GORM AutoMigrate**

---

## 10. Hot Reload

### ตัวเลือก

| Tool | ข้อดี | ข้อเสีย |
|------|-------|---------|
| **Air** | ยอดนิยมสูงสุด, config ได้, เห็น log สวย | ต้องติดตั้งแยก |
| **realize** | ครบฟีเจอร์ | ไม่ค่อย maintain แล้ว |
| **Manual** | ไม่ต้องติดตั้งอะไร | เสียเวลามาก |

### ที่เลือก
> **Air** (`github.com/air-verse/air`)

---

## 9. API Response Format

### ตัวเลือก

| Format | ข้อดี | ข้อเสีย |
|--------|-------|---------|
| **Wrapper** | Frontend จัดการง่าย, สม่ำเสมอทุก endpoint, ดูเป็น professional | เขียน response เพิ่มนิดหน่อย |
| **ตรงๆ** | เขียนง่าย โค้ดน้อย | แต่ละ endpoint return ต่างกัน, Frontend งงเวลา error |

### ที่เลือก
> **Wrapper Format**

### รูปแบบ
```json
// สำเร็จ
{ "success": true, "message": "...", "data": { ... } }

// ผิดพลาด
{ "success": false, "message": "...", "data": null }
```

---

## 8. Input Validation

### ตัวเลือก

| Library | ข้อดี | ข้อเสีย |
|---------|-------|---------|
| **go-playground/validator v10** | ยอดนิยมสูงสุด, คล้าย Data Annotations, Gin รองรับในตัว | error message ดิบๆ ต้องแปลงเองนิดหน่อย |
| **ozzo-validation** | error message สวยกว่า, เขียนแบบ code แทน tag | ไม่ integrate กับ Gin โดยตรง, เขียนเยอะกว่า |
| **Manual (if statements)** | ควบคุมได้เต็มที่ | เขียนเยอะมาก, ซ้ำซาก |

### ที่เลือก
> **go-playground/validator v10** (built-in กับ Gin ผ่าน `binding` tag)
