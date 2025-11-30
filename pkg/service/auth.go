package service

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"time"
	todo "todo-app"
	"todo-app/pkg/repository"

	"github.com/dgrijalva/jwt-go"
)

const salt = "wdwdcvve"
const signingKey = "c7f8d0e5b9a4f1d2c6e3b7a8d9f1c2b3"
const tokenTTL = 12 * time.Hour

type tokenClaims struct {
	jwt.StandardClaims
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
}

type AuthService struct {
	repo repository.Authorization
}

func NewAuthService(repo repository.Authorization) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) CreateUser(user todo.User) (int, error) {
	user.Password = generatePasswordHash(user.Password)
	return s.repo.CreateUser(user)
}

func (s *AuthService) GenerateToken(username, password string) (string, error) {
	user, err := s.repo.GetUser(username, generatePasswordHash(password))
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &tokenClaims{
		jwt.StandardClaims{
			ExpiresAt: time.Now().Add(tokenTTL).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
		user.Id,
		user.Name,
		user.Username,
	})

	return token.SignedString([]byte(signingKey))
}

func (s *AuthService) ParseToken(accessToke string) (todo.User, error) {
	token, err := jwt.ParseWithClaims(accessToke, &tokenClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("invalid signing method")
			}
			return []byte(signingKey), nil
		})

	if err != nil {
		return todo.User{}, err
	}

	claims, ok := token.Claims.(*tokenClaims)
	if !ok {
		return todo.User{}, errors.New("token claims are not of type *tokenClaims")
	}

	return todo.User{Id: claims.Id, Name: claims.Name, Username: claims.Username}, err
}

func generatePasswordHash(password string) string {
	hash := sha1.New()
	hash.Write([]byte(password))

	return fmt.Sprintf("%x", hash.Sum([]byte(salt)))
}
