package domain

import (
	"context"
	"errors"
	"fmt"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	authPorts "github.com/Vovarama1992/go-goblin/internal/auth/ports"
	userModels "github.com/Vovarama1992/go-goblin/internal/user/models"
	userPorts "github.com/Vovarama1992/go-goblin/internal/user/ports"
	walletPorts "github.com/Vovarama1992/go-goblin/internal/wallet/ports"
	"github.com/Vovarama1992/go-utils/logger"
)

type Service struct {
	userService   userPorts.UserService
	walletService walletPorts.Service
	jwtSecret     string
	tokenTTL      time.Duration
	log           logger.Logger
}

func NewService(
	u userPorts.UserService,
	w walletPorts.Service,
	jwtSecret string,
	tokenTTL time.Duration,
	l logger.Logger,
) *Service {
	return &Service{
		userService:   u,
		walletService: w,
		jwtSecret:     jwtSecret,
		tokenTTL:      tokenTTL,
		log:           l,
	}
}

// CreateToken — генерация JWT токена
func (s *Service) CreateToken(user *userModels.User) (string, error) {
	claims := jwt.MapClaims{
		"id":  user.ID,
		"exp": time.Now().Add(s.tokenTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		s.log.Log(logger.LogEntry{
			Level:   "error",
			Message: "[auth.CreateToken] signing failed",
			Error:   err,
			Service: "auth",
			Method:  "CreateToken",
		})
		return "", err
	}

	s.log.Log(logger.LogEntry{
		Level:   "info",
		Message: fmt.Sprintf("[auth.CreateToken] token created for userID=%d", user.ID),
		Service: "auth",
		Method:  "CreateToken",
	})
	return signed, nil
}

// ValidateToken — проверка токена и возврат userID
func (s *Service) ValidateToken(tokenStr string) (int64, error) {
	tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !tok.Valid {
		s.log.Log(logger.LogEntry{
			Level:   "warn",
			Message: "[auth.ValidateToken] invalid or expired token",
			Error:   err,
			Service: "auth",
			Method:  "ValidateToken",
		})
		return 0, errors.New("invalid or expired token")
	}

	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid token claims")
	}

	uid, ok := claims["id"].(float64)
	if !ok {
		return 0, errors.New("invalid user id in token")
	}

	s.log.Log(logger.LogEntry{
		Level:   "info",
		Message: fmt.Sprintf("[auth.ValidateToken] token valid, userID=%d", int64(uid)),
		Service: "auth",
		Method:  "ValidateToken",
	})
	return int64(uid), nil
}

// Register — регистрация нового пользователя с Tron-кошельком
func (s *Service) Register(ctx context.Context, email, password, name string) (int64, string, error) {
	existing, err := s.userService.GetByEmail(ctx, email)
	if err != nil {
		return 0, "", err
	}
	if existing != nil {
		return 0, "", errors.New("user with this email already exists")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, "", err
	}

	uid, err := s.userService.Create(ctx, email, string(hashed), name)
	if err != nil {
		return 0, "", err
	}

	_, addr, err := s.walletService.CreateTronWallet(ctx, uid)
	if err != nil {
		return 0, "", err
	}

	s.log.Log(logger.LogEntry{
		Level:   "info",
		Message: fmt.Sprintf("[auth.Register] user created id=%d email=%s", uid, email),
		Service: "auth",
		Method:  "Register",
	})
	return uid, addr, nil
}

func (s *Service) ValidateUser(ctx context.Context, email, password string) (*userModels.User, error) {
	user, err := s.userService.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

var _ authPorts.Service = (*Service)(nil)
