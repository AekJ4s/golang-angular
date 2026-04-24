# Angular Project — Decision Log

## ข้อมูลโปรเจกต์
- **ชื่อโปรเจกต์:** angular-frontend
- **วัตถุประสงค์:** ข้อสอบสัมภาษณ์งาน — ระบบ Register / Login พร้อม JWT

### Brief ข้อสอบ
| หน้า | รายละเอียด |
|---|---|
| IT 02-1 | หน้าหลัก — มีปุ่ม "สมัครสมาชิก" และฟอร์ม Login (User + Password) พร้อมปุ่ม "ลงชื่อเข้าใช้งาน" |
| IT 02-2 | ฟอร์มสมัครสมาชิก — กรอก User, Password, Confirm Password (แสดงเป็น *), Password ต้องตรงกัน, บันทึกลง DB แบบเข้ารหัส แล้วกลับ IT 02-1 |
| IT 02-3 | หน้าหลังล็อกอิน — แสดงชื่อผู้ใช้, ใช้ JWT validation |

### Backend API (Golang, localhost:8080)
| Endpoint | Method | Body | Response |
|---|---|---|---|
| `/api/v1/auth/register` | POST | `{ username, password, confirm_password }` | `{ success, message }` |
| `/api/v1/auth/login` | POST | `{ username, password }` | `{ success, data: { access_token, refresh_token, username } }` |
| `/api/v1/auth/refresh` | POST | `{ refresh_token }` | `{ success, data: { access_token } }` |

บันทึกการตัดสินใจในการสร้าง Angular Web Application

---

## คำถามที่ 1: Angular Version

### คำแนะนำ
| | ตัวเลือก A — Angular 17+ (Standalone) | ตัวเลือก B — Angular แบบเดิม (Module-based) |
|---|---|---|
| **ข้อดี** | เขียนโค้ดน้อยกว่า, เรียบง่ายกว่า, ทิศทางอนาคตของ Angular | คุ้นเคยถ้าเคยเรียนจาก tutorial เก่า, เอกสารเยอะ |
| **ข้อเสีย** | tutorial เก่าๆ บางส่วนอาจไม่ตรง | ต้องเข้าใจ NgModule เพิ่ม, โค้ดเยอะกว่า |

> **บริบทผู้ใช้:** มาจาก RazorPages (server-side) — แนะนำ **ตัวเลือก A** เพราะมีแนวคิดน้อยกว่า เหมาะสำหรับการเริ่มต้นใหม่

### การตัดสินใจ
> **ตัวเลือก A — Angular 17+ (Standalone Components)**

---

## คำถามที่ 2: CSS Framework / Styling

### คำแนะนำ
| | ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|---|
| A | Tailwind CSS | ยืดหยุ่นสูง, ไม่ต้องตั้งชื่อ class | HTML ดูยาว, ต้องเรียนรู้ utility class |
| B | Angular Material | Component สำเร็จรูป, สไตล์ Google | ดัดแปลงยาก, ผูกติดกับ Material Design |
| C | Bootstrap | คุ้นเคย, เอกสารเยอะ, ชุมชนใหญ่ | style อาจดูคล้ายกันทุกเว็บ |
| D | CSS ล้วน | ควบคุมได้ 100% | ใช้เวลานาน, ต้องเขียนเอง |

### การตัดสินใจ
> **ตัวเลือก C — Bootstrap**

---

## คำถามที่ 3: โครงสร้างโปรเจกต์ (Project Structure)

### คำแนะนำ
| | ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|---|
| A | Feature-based | แต่ละฟีเจอร์อยู่ครบในที่เดียว, scale ได้ดี | ต้องวางแผนโครงสร้างตั้งแต่ต้น |
| B | Type-based | เข้าใจง่ายตอนเริ่ม | โปรเจกต์ใหญ่ขึ้นจะยุ่ง, หาไฟล์ยาก |

### การตัดสินใจ
> **ตัวเลือก A — Feature-based**

---

## คำถามที่ 4: State Management

### คำแนะนำ
| | ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|---|
| A | Angular Service + RxJS | ไม่ต้องติดตั้งเพิ่ม, เป็นมาตรฐาน Angular | โปรเจกต์ใหญ่มากอาจจัดการยาก |
| B | NgRx | โครงสร้างชัดเจน, เหมาะทีมใหญ่ | เรียนรู้ยาก, โค้ดเยอะ |
| C | Angular Signals | ใหม่, เขียนง่าย | tutorial ยังน้อย |

### การตัดสินใจ
> **ตัวเลือก A — Angular Service + RxJS**

---

## คำถามที่ 5: Routing Strategy

### คำแนะนำ
| | ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|---|
| A | Lazy Loading | โหลดครั้งแรกเร็ว, เหมาะโปรเจกต์ใหญ่ | ตั้งค่าซับซ้อนกว่าเล็กน้อย |
| B | Eager Loading | ตั้งค่าง่าย | โหลดครั้งแรกช้าถ้ามีหลายหน้า |

### การตัดสินใจ
> **ตัวเลือก A — Lazy Loading**

---

## คำถามที่ 6: HTTP Communication

### คำแนะนำ
| | ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|---|
| A | HttpClient (Angular) | ในตัวเลย, ทำงานกับ RxJS ได้ดี, มาตรฐาน Angular | ต้องเข้าใจ Observable |
| B | Axios | คุ้นเคยถ้าเคยทำ React/Vue | ต้องติดตั้งเพิ่ม, ไม่ได้ออกแบบมาสำหรับ Angular |

### การตัดสินใจ
> **ตัวเลือก A — HttpClient**

---

## คำถามที่ 7: Authentication Strategy

### คำแนะนำ
| | ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|---|
| A | JWT | มาตรฐาน SPA, ไม่ต้องพึ่ง Server Session | ต้องจัดการ Token เอง (เก็บ, หมดอายุ) |
| B | Session-based | คล้าย RazorPages, Server จัดการให้ | Backend ต้องรองรับ, scale ยากกว่า |
| C | OAuth2 / SSO | ไม่ต้องสร้างระบบ Login เอง | ซับซ้อนในการตั้งค่า |

### การตัดสินใจ
> **ตัวเลือก A — JWT**

---

## คำถามที่ 8: Form Handling

### คำแนะนำ
| | ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|---|
| A | Reactive Forms | ยืดหยุ่นสูง, Angular แนะนำ, เหมาะฟอร์มซับซ้อน | เขียน TypeScript เพิ่มขึ้น |
| B | Template-driven Forms | คล้าย asp-for ใน RazorPages, เขียนใน HTML | ฟอร์มซับซ้อนจัดการยาก |

### การตัดสินใจ
> **ตัวเลือก B — Template-driven Forms**

---

## คำถามที่ 9: Testing

### คำแนะนำ
| | ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|---|
| A | Unit Test (Jasmine + Karma) | ระบบมั่นคง, มีใน Angular แล้ว | ใช้เวลาเขียนเพิ่ม |
| B | ไม่เขียน Test | เร็วกว่าตอนเริ่ม | เสี่ยงบั๊กเมื่อโค้ดโตขึ้น |

### การตัดสินใจ
> **ตัวเลือก A — Unit Test (Jasmine + Karma)**

---

## คำถามที่ 10: Code Quality Tools

### คำแนะนำ
| | ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|---|
| A | ESLint + Prettier | โค้ดสม่ำเสมอ, แจ้งเตือนข้อผิดพลาด | มีข้อจำกัดในการเขียน |
| B | ไม่ใช้ | อิสระในการเขียน | โค้ดอาจไม่สม่ำเสมอ |

### การตัดสินใจ
> **ตัวเลือก B — ไม่ใช้ ESLint/Prettier**

---

## สรุปการตัดสินใจทั้งหมด

| หัวข้อ | การตัดสินใจ |
|---|---|
| Angular Version | Angular 17+ (Standalone Components) |
| CSS Framework | Bootstrap |
| Project Structure | Feature-based |
| State Management | Angular Service + RxJS |
| Routing Strategy | Lazy Loading |
| HTTP Communication | HttpClient |
| Authentication | JWT |
| Form Handling | Template-driven Forms |
| Testing | Unit Test (Jasmine + Karma) |
| Code Quality | ไม่ใช้ ESLint/Prettier |

