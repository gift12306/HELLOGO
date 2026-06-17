package controller

import (
	"desktop-demo/internal/model"
	"desktop-demo/internal/service"
	"desktop-demo/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UserController 用户控制器
type UserController struct {
	service *service.UserService
}

// NewUserController 构造函数
func NewUserController(s *service.UserService) *UserController {
	return &UserController{service: s}
}

// ListUsers godoc
// @Summary      获取用户列表（分页）
// @Description  返回分页的用户数据，支持按页数和每页条数查询
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        page      query     int  false  "页码，默认1"  minimum(1)
// @Param        page_size query     int  false  "每页条数，默认10，最大100"  minimum(1)  maximum(100)
// @Success      200       {object}  response.Res{data=object{list=[]model.User,total=int,total_pages=int,page=int}}
// @Failure      500       {object}  response.Res
// @Router       /api/users [get]
func (ctrl *UserController) ListUsers(c *gin.Context) {
	// 解析分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// 参数校验
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	users, total, err := ctrl.service.ListUsers(page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "查询失败")
		return
	}

	totalPages := (int(total) + pageSize - 1) / pageSize

	response.Success(c, gin.H{
		"list":        users,
		"total":       total,
		"total_pages": totalPages,
		"page":        page,
	})
}

// CreateUser godoc
// @Summary      创建用户
// @Description  新增一个用户（无需登录）
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        user  body      model.User  true  "用户信息（只需提供 name 和 age）"
// @Success      200   {object}  response.Res{data=model.User}
// @Failure      400   {object}  response.Res
// @Router       /api/user [post]
func (ctrl *UserController) CreateUser(c *gin.Context) {
	var u model.User
	if err := c.ShouldBindJSON(&u); err != nil {
		response.Error(c, http.StatusBadRequest, "参数格式错误: "+err.Error())
		return
	}
	if err := ctrl.service.CreateUser(&u); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, u)
}

// UpdateUser godoc
// @Summary      更新用户
// @Description  修改指定ID的用户信息（需要登录）
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        id    path      int               true  "用户ID"
// @Param        user  body      model.User        true  "新信息（只需提供 name 和 age）"
// @Success      200   {object}  response.Res
// @Failure      400   {object}  response.Res
// @Failure      401   {object}  response.Res
// @Failure      404   {object}  response.Res
// @Security     ApiKeyAuth
// @Router       /api/user/{id} [put]
func (ctrl *UserController) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "参数格式错误")
		return
	}
	if err := ctrl.service.UpdateUser(id, req.Name, req.Age); err != nil {
		// 可以区分是校验错误还是未找到
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, nil)
}

// DeleteUser godoc
// @Summary      删除用户
// @Description  删除指定ID的用户（需要登录）
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "用户ID"
// @Success      200  {object}  response.Res
// @Failure      401  {object}  response.Res
// @Failure      404  {object}  response.Res
// @Security     ApiKeyAuth
// @Router       /api/user/{id} [delete]
func (ctrl *UserController) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if err := ctrl.service.DeleteUser(id); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, nil)
}
