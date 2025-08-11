package utils

import (
	"github.com/golang-jwt/jwt/v5"
	"strconv"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	jwt.RegisteredClaims
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func GenerateJWT(userID uuid.UUID, email, secret string, accessTokenExpiredMinutes int) (string, time.Time, string, time.Time, error) {
	expirationTime := time.Now().Add(time.Duration(accessTokenExpiredMinutes) * time.Minute)

	refreshToken, expirationTimeRefreshToken, err := GenerateRefreshToken(userID, secret)
	if err != nil {
		panic(err)
	}

	claims := &Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))

	return tokenString, expirationTime, refreshToken, expirationTimeRefreshToken, err
}

func ValidateJWT(tokenString, secret string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, jwt.ErrTokenMalformed
	}

	// Check if token is expired
	if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, jwt.ErrTokenExpired
	}

	return claims, nil
}

func GenerateRefreshToken(userID uuid.UUID, secret string) (string, time.Time, error) {
	// string to int
	i, err := strconv.Atoi("10080") // default 7 days in minutes
	if err != nil {
		// ... handle error
		panic(err)
	}

	expirationTime := time.Now().Add(time.Duration(i) * time.Minute) // 7 days

	claims := &jwt.RegisteredClaims{
		Subject:   userID.String(),
		ExpiresAt: jwt.NewNumericDate(expirationTime),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(secret))
	return signedToken, expirationTime, err
}

// ValidateRefreshToken validates a refresh token and returns the claims (including user ID)
func ValidateRefreshToken(tokenString, secret string) (*Claims, error) {
	if tokenString == "" {
		return nil, jwt.ErrTokenMalformed // or errors.New("refresh token is empty")
	}
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, jwt.ErrTokenMalformed
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, err
	}
	return &Claims{UserID: userID, RegisteredClaims: *claims}, nil
}
