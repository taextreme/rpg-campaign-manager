package service

import (
	"crypto/md5"
	"encoding/hex"
	"net/http"
	"os"
	"common/auth"
	"user-service/model"
	"user-service/repository"

	"github.com/labstack/echo/v4"
)

// Contain All Authenticate Service Functions and a user repository
type AuthService struct {
	userRepository repository.UserRepository
}

// Logic Service Logic.
// Query a User Data from user repository.
// Return Error if get error from repository.
// Compare MD5 Hash password between request and user data.
// Generate Jwt Token using User ID, Username and IsAdmin boolean.
// Return accesss token or error from generating token.
func (svc AuthService) Login(request model.LoginRequest) (*string, *echo.HTTPError) {
	userEntity, err := svc.userRepository.FindUserByUserName(request.UserName)
	if err != nil {
		return nil, err
	}
	if GetMd5Hash(request.Password) != userEntity.Password {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "wrong pssword")
	}
	token, tokenErr := auth.GenerateToken(userEntity.ID, request.UserName, userEntity.IsAdmin, []byte(os.Getenv("JWT_SECRET")))
	if tokenErr != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, "failed to generate token")
	}
	return &token, nil
}

// Help function for encode a string to MD5 Hash.
func GetMd5Hash(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

func NewAuthService(userRepository repository.UserRepository) AuthService {
	return AuthService{userRepository}
}
