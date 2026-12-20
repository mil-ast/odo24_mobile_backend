package jwt

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/mil-ast/odo24_mobile_backend/domain"
)

const (
	accessTokenExp  = time.Minute * 20
	refreshTokenExp = time.Hour * 24 * 30 * 6
)

type Tokens struct {
	accessPrivate  *rsa.PrivateKey
	accessPublic   *rsa.PublicKey
	refreshPrivate *rsa.PrivateKey
	refreshPublic  *rsa.PublicKey
}

func Load(accessPrivatePath, accessPublicPath, refreshPrivatePath, refreshPublicPath string) (*Tokens, error) {
	accessPrivate, err := readPrivate(accessPrivatePath)
	if err != nil {
		return nil, err
	}
	accessPublic, err := readPublic(accessPublicPath)
	if err != nil {
		return nil, err
	}
	refreshPrivate, err := readPrivate(refreshPrivatePath)
	if err != nil {
		return nil, err
	}
	refreshPublic, err := readPublic(refreshPublicPath)
	if err != nil {
		return nil, err
	}

	return &Tokens{
		accessPrivate:  accessPrivate,
		accessPublic:   accessPublic,
		refreshPrivate: refreshPrivate,
		refreshPublic:  refreshPublic,
	}, nil
}

func (t *Tokens) Issue(userID uint64) (*domain.AuthResult, string, error) {
	tokenUUID := uuid.New().String()

	access := jwtlib.New(jwtlib.SigningMethodRS256)
	accessClaims := access.Claims.(jwtlib.MapClaims)
	accessClaims["exp"] = time.Now().Add(accessTokenExp).Unix()
	accessClaims["uid"] = userID
	accessClaims["uuid"] = tokenUUID

	accessToken, err := access.SignedString(t.accessPrivate)
	if err != nil {
		log.Printf("error signing token: %v\n", err)
		return nil, tokenUUID, domain.ErrSigningToken
	}

	refresh := jwtlib.New(jwtlib.SigningMethodRS256)
	refreshClaims := refresh.Claims.(jwtlib.MapClaims)
	refreshClaims["exp"] = time.Now().Add(refreshTokenExp).Unix()
	refreshClaims["uuid"] = tokenUUID

	refreshToken, err := refresh.SignedString(t.refreshPrivate)
	if err != nil {
		log.Printf("error signing token: %v\n", err)
		return nil, tokenUUID, domain.ErrSigningToken
	}

	return &domain.AuthResult{AccessToken: accessToken, RefreshToken: refreshToken}, tokenUUID, nil
}

func (t *Tokens) AccessIdentity(token string) (uint64, string, error) {
	parsed, err := t.parse(token, t.accessPublic)
	if err != nil {
		return 0, "", err
	}
	claims, ok := parsed.Claims.(jwtlib.MapClaims)
	if !ok {
		return 0, "", errors.New("claims is empty")
	}
	userID, ok := userIDFromClaims(claims)
	if !ok {
		return 0, "", errors.New("uid is empty")
	}
	tokenUUID, ok := uuidFromClaims(claims)
	if !ok {
		return 0, "", errors.New("uuid is empty")
	}
	return userID, tokenUUID, nil
}

func (t *Tokens) RefreshIdentity(accessToken, refreshToken string) (uint64, string, error) {
	access, err := t.parse(accessToken, t.accessPublic, jwtlib.WithoutClaimsValidation())
	if err != nil {
		return 0, "", err
	}
	refresh, err := t.parse(refreshToken, t.refreshPublic)
	if err != nil {
		if errors.Is(err, jwtlib.ErrTokenExpired) {
			return 0, "", domain.ErrUnauthorized
		}
		return 0, "", err
	}

	accessClaims, ok := access.Claims.(jwtlib.MapClaims)
	if !ok {
		return 0, "", errors.New("AccessTokenClaimsIsEmpty")
	}
	refreshClaims, ok := refresh.Claims.(jwtlib.MapClaims)
	if !ok {
		return 0, "", errors.New("RefreshTokenClaimsIsEmpty")
	}

	accessUUID, ok := uuidFromClaims(accessClaims)
	if !ok {
		return 0, "", errors.New("access uuid is empty")
	}
	refreshUUID, ok := uuidFromClaims(refreshClaims)
	if !ok {
		return 0, "", errors.New("refresh uuid is empty")
	}
	if accessUUID != refreshUUID {
		log.Printf("accessUUID=%s, refreshUUID=%s", accessUUID, refreshUUID)
		return 0, "", errors.New("accessUUID not equal refreshUUID")
	}

	userID, ok := userIDFromClaims(accessClaims)
	if !ok {
		return 0, "", errors.New("access uid is empty")
	}
	return userID, refreshUUID, nil
}

func (t *Tokens) parse(tokenString string, key *rsa.PublicKey, options ...jwtlib.ParserOption) (*jwtlib.Token, error) {
	return jwtlib.Parse(tokenString, func(token *jwtlib.Token) (interface{}, error) {
		if token.Method != jwtlib.SigningMethodRS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return key, nil
	}, options...)
}

func readPrivate(path string) (*rsa.PrivateKey, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return jwtlib.ParseRSAPrivateKeyFromPEM(body)
}

func readPublic(path string) (*rsa.PublicKey, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return jwtlib.ParseRSAPublicKeyFromPEM(body)
}

func userIDFromClaims(claims jwtlib.MapClaims) (uint64, bool) {
	value, ok := claims["uid"].(float64)
	if !ok || value < 0 || value != math.Trunc(value) {
		return 0, false
	}
	return uint64(value), true
}

func uuidFromClaims(claims jwtlib.MapClaims) (string, bool) {
	value, ok := claims["uuid"].(string)
	if !ok || value == "" {
		return "", false
	}
	return value, true
}
