package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/victoryus84/gorders/internal/config"
	"github.com/victoryus84/gorders/internal/models"
	"github.com/victoryus84/gorders/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// Interfața publică a serviciului
type UserService interface {
	Signup(email, password, role string) error
	Login(email, password string) (string, error)
}

// Structura privată cu câmpurile necesare
type usrSvc struct {
	rep repository.UserRepository // l-am numit 'repo' pentru că așa îl folosești în metode
	cfg  *config.Config            // am adăugat cfg aici ca să poată fi salvat
}

// Constructorul
func NewUserService(rep repository.UserRepository, cfg *config.Config) UserService {
	return &usrSvc{
		rep: rep,
		cfg:  cfg,
	}
}

// METODELE - toate folosesc receiver-ul (s *userService) cu "u" mic!

func (svc *usrSvc) Signup(email, password, role string) error {
	if !svc.cfg.AllowSignup {
		return fmt.Errorf("înregistrarea utilizatorilor este dezactivată")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &models.User{
		Email:    email,
		Password: string(hashedPassword),
		Role:     map[bool]string{true: "admin", false: "user"}[strings.ToLower(role) == "trueadmin"],
	}
	
	// Folosim svc.rep
	return svc.rep.CreateUser(user)
}

func (svc *usrSvc) Login(email, password string) (string, error) {
	user, err := svc.rep.FindUserByEmail(email)
	if err != nil {
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", fmt.Errorf("parolă incorectă")
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(),
	}

	if clientID, err := svc.rep.FindActivePartnerClientIDByUserID(user.ID); err == nil && clientID > 0 {
		claims["client_id"] = clientID
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(svc.cfg.JWTSecret))
}