package errors

import "errors"

var (
	ErrUserNotFound      = errors.New("ไม่พบ user")
	ErrUsernameExists    = errors.New("username นี้มีอยู่แล้ว")
	ErrInvalidCredential = errors.New("username หรือ password ไม่ถูกต้อง")
	ErrPasswordMismatch  = errors.New("password และ confirm password ไม่ตรงกัน")
	ErrInvalidToken      = errors.New("token ไม่ถูกต้องหรือหมดอายุ")
)
