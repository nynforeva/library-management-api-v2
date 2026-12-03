package services

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"library-management-api/internal/models"
	"library-management-api/internal/repository"
)

type AuthService struct {
	repo   *repository.Repository
	secret []byte
}

type Claims struct {
	UserID int    `json:"userId"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func NewAuthService(repo *repository.Repository, secret string) (*AuthService, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must contain at least 32 characters")
	}

	return &AuthService{
		repo:   repo,
		secret: []byte(secret),
	}, nil
}

func (s *AuthService) Register(
	ctx context.Context,
	username string,
	email string,
	password string,
) (*models.User, error) {
	username = strings.TrimSpace(username)
	email = strings.ToLower(strings.TrimSpace(email))

	if username == "" || email == "" {
		return nil, &APIError{400, "INVALID_DATA", "Заполните обязательные поля"}
	}

	address, err := mail.ParseAddress(email)

	if err != nil || address.Address != email {
		return nil, &APIError{400, "INVALID_EMAIL", "Некорректный Email"}
	}

	if len(password) < 8 || len(password) > 72 {
		return nil, &APIError{400, "INVALID_PASSWORD", "Пароль должен содержать от 8 до 72 байт"}
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, &APIError{500, "HASH_ERROR", "Ошибка обработки пароля"}
	}

	user, err := s.repo.CreateUser(ctx, models.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		Role:         models.RoleUser,
	})

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, &APIError{409, "USER_ALREADY_EXISTS", "Email или имя пользователя уже используется"}
		}

		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.repo.GetUserByEmail(ctx, email)

	if errors.Is(err, sql.ErrNoRows) {
		return "", &APIError{401, "INVALID_CREDENTIALS", "Неверный Email или пароль"}
	}

	if err != nil {
		return "", err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		return "", &APIError{401, "INVALID_CREDENTIALS", "Неверный Email или пароль"}
	}

	return s.GenerateToken(user)
}

func (s *AuthService) GenerateToken(user *models.User) (string, error) {
	now := time.Now()

	claims := Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "library-management-api",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(s.secret)
}

func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return s.secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer("library-management-api"),
	)

	if err != nil || token == nil || !token.Valid {
		return nil, &APIError{401, "INVALID_TOKEN", "Недействительный или просроченный токен"}
	}

	if claims.UserID <= 0 {
		return nil, &APIError{401, "INVALID_TOKEN", "Некорректный пользователь"}
	}

	if claims.Role != models.RoleAdmin && claims.Role != models.RoleUser {
		return nil, &APIError{401, "INVALID_TOKEN", "Некорректная роль"}
	}

	return claims, nil
}

func (s *AuthService) GetUser(ctx context.Context, id int) (*models.User, error) {
	user, err := s.repo.GetUserByID(ctx, id)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, &APIError{404, "USER_NOT_FOUND", "Пользователь не найден"}
	}

	return user, err
}
