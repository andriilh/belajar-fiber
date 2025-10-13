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

func (us userService) Show(ctx context.Context, id string) (dto.UserData, error) {
	persisted, err := us.userRepository.FindById(ctx, id)
	if err != nil {
		return dto.UserData{}, err
	}

	if persisted.ID == "" {
		return dto.UserData{}, errors.New("user data not found")
	}

	return dto.UserData{
		ID:    persisted.ID,
		Name:  persisted.Name,
		Email: persisted.Email,
	}, nil
}

func (us userService) Update(ctx context.Context, req dto.UpdateUserRequest) error {
	persisted, err := us.userRepository.FindById(ctx, req.ID)
	if err != nil {
		return err
	}

	if persisted.ID == "" {
		return errors.New("user data not found")
	}

	// Check if the email is used by other users
	// Check only if email is change
	if persisted.Email != req.Email {
		existedEmail, err := us.userRepository.FindByEmail(ctx, req.Email)
		if err != nil {
			return err
		}

		if existedEmail.ID != req.ID {
			return errors.New("email")
		}
	}

	persisted.Name = req.Name
	persisted.Email = req.Email
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	if req.Password != "" {
		bytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		persisted.Password = string(bytes)
	}

	return us.userRepository.Update(ctx, &persisted)
}

func (us userService) Delete(ctx context.Context, id string) error {
	persisted, err := us.userRepository.FindById(ctx, id)
	if err != nil {
		return err
	}

	if persisted.ID == "" {
		return errors.New("user data not found")
	}

	return us.userRepository.Delete(ctx, id)
}
