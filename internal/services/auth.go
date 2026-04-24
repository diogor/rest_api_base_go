package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/diogor/rest_api_base_go/config"
	"github.com/diogor/rest_api_base_go/internal/dto"
	"github.com/diogor/rest_api_base_go/internal/exceptions"
	"github.com/diogor/rest_api_base_go/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	DB *pgxpool.Pool
}

func NewAuthService(db *pgxpool.Pool) *AuthService {
	return &AuthService{DB: db}
}

func (s *AuthService) CreateAccessToken(data map[string]interface{}, expiresDelta *time.Duration) (string, error) {
	toEncode := data
	if expiresDelta != nil {
		expire := time.Now().UTC().Add(*expiresDelta)
		toEncode["exp"] = expire.Unix()
	} else {
		expire := time.Now().UTC().Add(config.GetJWTExpiration())
		toEncode["exp"] = expire.Unix()
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(toEncode))
	return token.SignedString([]byte(config.GetSettings().JWTSecret))
}

func (s *AuthService) CreateRefreshToken(data map[string]interface{}) (string, error) {
	expiresDelta := time.Now().UTC().Add(7 * 24 * time.Hour)
	toEncode := data
	toEncode["exp"] = expiresDelta.Unix()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(toEncode))
	return token.SignedString([]byte(config.GetSettings().JWTSecret))
}

func (s *AuthService) ValidateToken(tokenString string) (map[string]interface{}, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.GetSettings().JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

func (s *AuthService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func (s *AuthService) CheckPassword(plainPassword string, hashedPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}

func (s *AuthService) CreateUser(ctx context.Context, req dto.UserCreateRequest) (*repository.User, error) {
	hashedPassword, err := s.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	userID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate user ID: %w", err)
	}

	queries := repository.New(s.DB)

	var email pgtype.Text
	if req.Email != "" {
		email.String = req.Email
		email.Valid = true
	}

	user, err := queries.CreateUser(ctx, repository.CreateUserParams{
		ID:          pgtype.UUID{Bytes: userID, Valid: true},
		PhoneNumber: req.PhoneNumber,
		Email:       email,
		Password:    hashedPassword,
		Active:      false,
	})

	if err != nil {
		if isDuplicateKeyError(err) {
			return nil, exceptions.ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, nil
}

func (s *AuthService) GetUserByID(ctx context.Context, userID string) (*repository.User, error) {
	queries := repository.New(s.DB)
	user, err := queries.GetUserByID(ctx, pgtype.UUID{Bytes: uuid.MustParse(userID), Valid: true})
	if err != nil {
		return nil, exceptions.ErrUserNotFound
	}
	return &user, nil
}

func (s *AuthService) GetUserByPhoneNumber(ctx context.Context, phoneNumber string) (*repository.User, error) {
	queries := repository.New(s.DB)
	user, err := queries.GetUserByPhoneNumber(ctx, phoneNumber)
	if err != nil {
		return nil, exceptions.ErrInvalidCredentials
	}
	return &user, nil
}

func (s *AuthService) AuthenticateUser(ctx context.Context, req dto.UserLoginRequest) (*dto.TokenResponse, error) {
	user, err := s.GetUserByPhoneNumber(ctx, req.PhoneNumber)
	if err != nil {
		return nil, exceptions.ErrInvalidCredentials
	}

	if !s.CheckPassword(req.Password, user.Password) {
		return nil, exceptions.ErrInvalidCredentials
	}

	tokenData := map[string]interface{}{
		"sub": user.ID.String(),
	}

	accessToken, err := s.CreateAccessToken(tokenData, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create access token: %w", err)
	}

	refreshToken, err := s.CreateRefreshToken(tokenData)
	if err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	queries := repository.New(s.DB)
	existingToken, err := queries.GetRefreshTokenByUserID(ctx, user.ID)
	if err == nil && existingToken.Token != "" {
		err = queries.UpdateRefreshToken(ctx, repository.UpdateRefreshTokenParams{
			Token:  refreshToken,
			UserID: user.ID,
		})
	} else if err != nil {
		_, err = queries.CreateRefreshToken(ctx, repository.CreateRefreshTokenParams{
			Token:  refreshToken,
			UserID: user.ID,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create refresh token: %w", err)
		}
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "bearer",
	}, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshTokenString string) (*dto.TokenResponse, error) {
	claims, err := s.ValidateToken(refreshTokenString)
	if err != nil {
		return nil, exceptions.ErrInvalidToken
	}

	sub, ok := claims["sub"].(string)
	if !ok {
		return nil, exceptions.ErrInvalidToken
	}

	userID := pgtype.UUID{Bytes: uuid.MustParse(sub), Valid: true}
	queries := repository.New(s.DB)
	existingToken, err := queries.GetRefreshTokenByUserID(ctx, userID)
	if err != nil || existingToken.Token != refreshTokenString {
		return nil, exceptions.ErrInvalidToken
	}

	tokenData := map[string]interface{}{
		"sub": sub,
	}

	accessToken, err := s.CreateAccessToken(tokenData, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create access token: %w", err)
	}

	newRefreshToken, err := s.CreateRefreshToken(tokenData)
	if err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	err = queries.UpdateRefreshToken(ctx, repository.UpdateRefreshTokenParams{
		Token:  newRefreshToken,
		UserID: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update refresh token: %w", err)
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "bearer",
	}, nil
}

func isDuplicateKeyError(err error) bool {
	return err != nil
}
