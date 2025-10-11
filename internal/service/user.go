package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/andriilh/belajar-fiber/domain"
	"github.com/andriilh/belajar-fiber/dto"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	userRepository domain.UserRepository
}

func NewUser(userRepository domain.UserRepository) domain.UserService {
	return &userService{
		userRepository: userRepository,
	}
}

func (us userService) Index(ctx context.Context) ([]dto.UserData, error) {
	customers, err := us.userRepository.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var userData []dto.UserData
	for _, v := range customers {
		userData = append(userData, dto.UserData{
			ID:    v.ID,
			Name:  v.Name,
			Email: v.Email,
		})
	}

	return userData, nil
}

func (us userService) Create(ctx context.Context, req dto.CreateUserRequest) error {
	persisted, err := us.userRepository.FindByEmail(ctx, req.Email)
	if err != nil {
		return err
	}

	if persisted.Email == req.Email {
		return errors.New("email")
	}

	bytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := domain.User{
		ID:        uuid.NewString(),
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(bytes),
		CreatedAt: sql.NullTime{Valid: true, Time: time.Now()},
	}

	return us.userRepository.Save(ctx, &user)
}
