package service

import (
	"context"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"notes-project/internal/config"
	"notes-project/internal/logger"
	"notes-project/internal/models"
	"notes-project/internal/repository"
	"notes-project/pkg/auth"
	"strconv"
	"strings"
)

type UserService struct {
	UserRepository repository.UserRepository
	TokenManager   auth.TokenManager
	Config         *config.Config
}

func NewUserService(repo repository.UserRepository, manager auth.TokenManager, config *config.Config) UserService {
	return UserService{
		UserRepository: repo,
		TokenManager:   manager,
		Config:         config}
}

func (u *UserService) SignIn(ctx context.Context, in SignIn) (*models.AuthResponse, error) {
	logger.Get().Info(ctx, "Регистрация нового пользователя", logrus.Fields{
		"username": strings.ToLower(in.UserName),
	})

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)

	if err != nil {
		logger.Get().Error(ctx, "Ошибка при хэшировании пароля", logrus.Fields{
			"error": err.Error(),
		})
		return nil, err
	}

	userID, err := u.UserRepository.CreateUser(ctx, strings.ToLower(in.UserName), string(hash))

	if err != nil {
		logger.Get().Error(ctx, "Ошибка при создании пользователя", logrus.Fields{
			"username": strings.ToLower(in.UserName),
			"error":    err.Error(),
		})
		return nil, err
	}

	jwt, err := u.TokenManager.NewJWT(strconv.Itoa(userID), u.Config.JwtTTLDuration)

	if err != nil {
		logger.Get().Error(ctx, "Ошибка при генерации JWT", logrus.Fields{
			"username": strings.ToLower(in.UserName),
			"error":    err.Error(),
		})
		return nil, err
	}

	logger.Get().Info(ctx, "Пользователь успешно зарегистрирован", logrus.Fields{
		"username": strings.ToLower(in.UserName),
	})

	return &models.AuthResponse{
		Data: &models.AuthData{
			Username:    in.UserName,
			AccessToken: jwt,
		},
	}, nil
}

func (u *UserService) Login(ctx context.Context, in Login) (*models.AuthResponse, error) {
	logger.Get().Info(ctx, "Попытка входа", logrus.Fields{
		"username": strings.ToLower(in.UserName),
	})

	user, err := u.UserRepository.GetUserByUsername(ctx, in.UserName)
	if err != nil {
		logger.Get().Error(ctx, "Пользователь не найден", logrus.Fields{
			"username": in.UserName,
			"error":    err.Error(),
		})
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password))
	if err != nil {
		logger.Get().Info(ctx, "Неверный пароль", logrus.Fields{
			"username": in.UserName,
		})
		return nil, err
	}

	jwt, err := u.TokenManager.NewJWT(strconv.Itoa(user.ID), u.Config.JwtTTLDuration)
	if err != nil {
		logger.Get().Error(ctx, "Ошибка при генерации JWT", logrus.Fields{
			"username": in.UserName,
			"error":    err.Error(),
		})
		return nil, err
	}

	logger.Get().Info(ctx, "Пользователь успешно вошёл", logrus.Fields{
		"username": in.UserName,
	})

	return &models.AuthResponse{
		Data: &models.AuthData{
			Username:    strings.ToLower(in.UserName),
			AccessToken: jwt,
		},
	}, nil
}
