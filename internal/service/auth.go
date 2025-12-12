package service

import (
	"crypto/sha1"
	"fmt"

	"github.com/vlad1xxx/todo-app/internal/domain"
	repo "github.com/vlad1xxx/todo-app/internal/repository"
)

const salt = "1jnmuiopg13ht89-q3h4t"

type AuthService struct {
	repo repo.Authorization
}

func NewAuthService(authorization repo.Authorization) *AuthService {
	return &AuthService{repo: authorization}
}

func (a *AuthService) CreateUser(user domain.User) (int, error) {
	user.Password = generatePasswordHash(user.Password)
	return a.repo.CreateUser(user)
}

func generatePasswordHash(password string) string {
	hash := sha1.New()
	hash.Write([]byte(password))

	return fmt.Sprintf("%x", hash.Sum([]byte(salt)))
}
