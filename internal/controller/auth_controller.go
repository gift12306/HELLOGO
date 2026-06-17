package controller

import (
	"desktop-demo/internal/service"
	"desktop-demo/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(s *service.AuthService) *AuthController {
	return &AuthController{authService: s}
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required"`
	Age      int    `json:"age"`
}

type LoginRequest struct {
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register godoc
// @Summary 注册新用户
// @Description 用户注册接口
// @Tags auth
// @Accept application/json
// @Produce application/json
// @Param body body RegisterRequest true "注册信息"
// @Success 200 {object} map[string]interface{}
// @Router /auth/register [post]
func (ctrl *AuthController) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}
	user, err := ctrl.authService.Register(req.Name, req.Password, req.Age)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, user)
}

// Login godoc
// @Summary 用户登录
// @Description 用户登录接口
// @Tags auth
// @Accept application/json
// @Produce application/json
// @Param body body LoginRequest true "登录信息"
// @Success 200 {object} map[string]interface{}
// @Router /auth/login [post]
func (ctrl *AuthController) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}
	token, err := ctrl.authService.Login(req.Name, req.Password)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	// 返回 token
	response.Success(c, gin.H{"token": token})
}
