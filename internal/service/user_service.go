package service

import (
	"desktop-demo/internal/model"
	"desktop-demo/internal/repository"
	"errors"
)

// UserService 用户业务逻辑层
type UserService struct {
	repo *repository.UserRepository
}

// NewUserService 构造函数
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// validateUser 校验用户信息（姓名、年龄）
func validateUser(name string, age int) error {
	if name == "" {
		return errors.New("姓名不能为空")
	}
	if len(name) > 20 {
		return errors.New("姓名不能超过20个字符")
	}
	if age < 0 {
		return errors.New("年龄不能为负数")
	}
	if age > 150 {
		return errors.New("年龄不能超过150岁")
	}
	return nil
}

// CreateUser 创建用户
func (s *UserService) CreateUser(user *model.User) error {
	if err := validateUser(user.Name, user.Age); err != nil {
		return err
	}
	return s.repo.Create(user)
}

// ListUsers 分页查询用户列表
func (s *UserService) ListUsers(page, pageSize int) ([]model.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return s.repo.FindAllWithPagination(page, pageSize)
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(id string, name string, age int) error {
	if err := validateUser(name, age); err != nil {
		return err
	}
	updates := map[string]interface{}{
		"name": name,
		"age":  age,
	}
	return s.repo.Update(id, updates)
}

// DeleteUser 删除用户（软删除）
func (s *UserService) DeleteUser(id string) error {
	return s.repo.Delete(id)
}
