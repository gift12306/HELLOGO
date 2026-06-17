package service

import (
	"desktop-demo/internal/model"
	"desktop-demo/internal/repository"
	"desktop-demo/pkg/jwt"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: repo}
}

// Register 注册新用户
func (s *AuthService) Register(name, password string, age int) (*model.User, error) {
	// 校验
	if name == "" || password == "" {
		return nil, errors.New("姓名和密码不能为空")
	}
	if age < 0 || age > 150 {
		return nil, errors.New("年龄不合法")
	}
	// 检查用户名是否已存在
	existing, _ := s.userRepo.FindByName(name)
	if existing != nil {
		return nil, errors.New("用户名已存在")
	}

	// 加密密码
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Name:     name,
		Age:      age,
		Password: string(hashed),
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	// 返回时不包含密码（因为 json:"-" 会自动忽略）
	return user, nil
}

// Login 登录验证
func (s *AuthService) Login(name, password string) (string, error) {
	user, err := s.userRepo.FindByName(name)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("用户名或密码错误")
		}
		return "", err
	}
	// 比较密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("用户名或密码错误")
	}
	// 生成 token
	token, err := jwt.GenerateToken(user.ID)
	if err != nil {
		return "", err
	}
	return token, nil
}
