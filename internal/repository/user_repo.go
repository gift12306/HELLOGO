package repository

import (
	"desktop-demo/internal/model"

	"gorm.io/gorm"
)

// UserRepository 用户数据访问层
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository 构造函数
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create 创建用户
func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// FindAllWithPagination 分页查询用户列表
func (r *UserRepository) FindAllWithPagination(page, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	var total int64
	offset := (page - 1) * pageSize

	// 先统计总数
	if err := r.db.Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// 分页查询
	err := r.db.Offset(offset).Limit(pageSize).Find(&users).Error
	return users, total, err
}

// Update 更新用户（使用 map 更新，支持零值）
func (r *UserRepository) Update(id string, updates map[string]interface{}) error {
	return r.db.Model(&model.User{}).Where("id = ?", id).Updates(updates).Error
}

// Delete 删除用户（软删除）
func (r *UserRepository) Delete(id string) error {
	return r.db.Delete(&model.User{}, id).Error
}

// FindByName 根据用户名查找用户（用于登录/注册校验）
func (r *UserRepository) FindByName(name string) (*model.User, error) {
	var user model.User
	err := r.db.Where("name = ?", name).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
