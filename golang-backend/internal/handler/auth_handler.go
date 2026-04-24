package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "golang-backend/internal/errors"
	"golang-backend/internal/model"
	"golang-backend/internal/service"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register godoc
// @Summary      สมัครสมาชิก
// @Description  รับ username, password, confirm_password แล้วบันทึกลงฐานข้อมูล
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      model.RegisterRequest  true  "ข้อมูลสมัครสมาชิก"
// @Success      201      {object}  model.Response
// @Failure      400      {object}  model.Response
// @Failure      409      {object}  model.Response
// @Failure      500      {object}  model.Response
// @Router       /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Message: err.Error(), Data: nil})
		return
	}

	if err := h.authService.Register(&req); err != nil {
		switch err {
		case apperrors.ErrPasswordMismatch:
			c.JSON(http.StatusBadRequest, model.Response{Success: false, Message: err.Error(), Data: nil})
		case apperrors.ErrUsernameExists:
			c.JSON(http.StatusConflict, model.Response{Success: false, Message: err.Error(), Data: nil})
		default:
			c.JSON(http.StatusInternalServerError, model.Response{Success: false, Message: "เกิดข้อผิดพลาดภายในระบบ", Data: nil})
		}
		return
	}

	c.JSON(http.StatusCreated, model.Response{Success: true, Message: "สมัครสมาชิกสำเร็จ", Data: nil})
}

// Login godoc
// @Summary      เข้าสู่ระบบ
// @Description  ตรวจสอบ username/password แล้วคืน JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      model.LoginRequest  true  "ข้อมูลเข้าสู่ระบบ"
// @Success      200      {object}  model.Response{data=model.LoginResponse}
// @Failure      400      {object}  model.Response
// @Failure      401      {object}  model.Response
// @Failure      500      {object}  model.Response
// @Router       /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Message: err.Error(), Data: nil})
		return
	}

	resp, err := h.authService.Login(&req)
	if err != nil {
		switch err {
		case apperrors.ErrInvalidCredential:
			c.JSON(http.StatusUnauthorized, model.Response{Success: false, Message: err.Error(), Data: nil})
		default:
			c.JSON(http.StatusInternalServerError, model.Response{Success: false, Message: "เกิดข้อผิดพลาดภายในระบบ", Data: nil})
		}
		return
	}

	c.JSON(http.StatusOK, model.Response{Success: true, Message: "เข้าสู่ระบบสำเร็จ", Data: resp})
}

// RefreshToken godoc
// @Summary      ขอ access token ใหม่
// @Description  ใช้ refresh token เพื่อขอ access token ใหม่
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      model.RefreshTokenRequest  true  "Refresh Token"
// @Success      200      {object}  model.Response{data=model.RefreshResponse}
// @Failure      401      {object}  model.Response
// @Router       /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req model.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Message: err.Error(), Data: nil})
		return
	}

	resp, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Message: err.Error(), Data: nil})
		return
	}

	c.JSON(http.StatusOK, model.Response{Success: true, Message: "refresh token สำเร็จ", Data: resp})
}
