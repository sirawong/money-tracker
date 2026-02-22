package token

import (
	"errors"
	"time"

	"aidanwoods.dev/go-paseto"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/config"
)

type PasetoMaker struct {
	secretKey paseto.V4SymmetricKey
}

type Payload struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiredAt time.Time `json:"expired_at"`
}

func (p *Payload) Valid() error {
	if time.Now().After(p.ExpiredAt) {
		return errors.New("token has expired")
	}
	return nil
}

func ProvidePasetoMaker(cfg config.Config) (*PasetoMaker, error) {
	if len(cfg.TokenSymmetricKey) != 32 {
		return nil, errors.New("invalid key size: must be exactly 32 characters")
	}
	key, err := paseto.V4SymmetricKeyFromBytes([]byte(cfg.TokenSymmetricKey))
	if err != nil {
		return nil, err
	}
	return &PasetoMaker{secretKey: key}, nil
}

func (m *PasetoMaker) CreateToken(userID uuid.UUID, duration time.Duration) (string, *Payload, error) {
	payload := &Payload{
		ID:        uuid.New(),
		UserID:    userID,
		IssuedAt:  time.Now(),
		ExpiredAt: time.Now().Add(duration),
	}

	token := paseto.NewToken()
	token.SetJti(payload.ID.String())
	token.SetIssuedAt(payload.IssuedAt)
	token.SetExpiration(payload.ExpiredAt)
	token.SetString("user_id", payload.UserID.String())

	signed := token.V4Encrypt(m.secretKey, nil)
	return signed, payload, nil
}

func (m *PasetoMaker) VerifyToken(tokenStr string) (*Payload, error) {
	parser := paseto.NewParser()
	parser.AddRule(paseto.NotExpired())

	token, err := parser.ParseV4Local(m.secretKey, tokenStr, nil)
	if err != nil {
		return nil, errors.New("token is invalid or expired")
	}

	userIDStr, err := token.GetString("user_id")
	if err != nil {
		return nil, errors.New("invalid token claims")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, errors.New("invalid user_id in token")
	}

	jti, _ := token.GetJti()
	tokenID, _ := uuid.Parse(jti)
	issuedAt, _ := token.GetIssuedAt()
	expiredAt, _ := token.GetExpiration()

	return &Payload{
		ID:        tokenID,
		UserID:    userID,
		IssuedAt:  issuedAt,
		ExpiredAt: expiredAt,
	}, nil
}
