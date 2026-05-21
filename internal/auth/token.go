package auth

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID int64
	Exp    time.Time
}

type TokenService struct {
	secret []byte
	now    func() time.Time
}

func NewTokenService(secret string) *TokenService {
	return &TokenService{
		secret: []byte(secret),
		now:    time.Now,
	}
}

type jwtPayload struct {
	Sub int64 `json:"sub"`
	Iat int64 `json:"iat"`
	Exp int64 `json:"exp"`
}

func (s *TokenService) Issue(ctx context.Context, userID int64, ttl time.Duration) (string, error) {
	_ = ctx
	now := s.now()
	// TODO(course): issue an HS256 JWT containing sub and exp.
	claims := jwt.MapClaims{
		"sub": strconv.FormatInt(userID, 10),
		"iat": now.Unix(),
		"exp": now.Add(ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

func (s *TokenService) Parse(ctx context.Context, rawToken string) (Claims, error) {
	_ = ctx

	parser := jwt.NewParser(jwt.WithTimeFunc(s.now))
	token, err := parser.Parse(rawToken, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}

		return s.secret, nil
	})
	if err != nil {
		return Claims{}, err
	}

	mapClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return Claims{}, errors.New("invalid token")
	}

	sub, err := mapClaims.GetSubject()
	if err != nil {
		return Claims{}, err
	}

	userID, err := strconv.ParseInt(sub, 10, 64)
	if err != nil {
		return Claims{}, err
	}

	exp, err := mapClaims.GetExpirationTime()
	if err != nil {
		return Claims{}, err
	}

	return Claims{
		UserID: userID,
		Exp:    exp.Time,
	}, nil
}
