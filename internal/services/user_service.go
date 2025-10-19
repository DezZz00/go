package services

import (
	"errors"
	"family/internal/models"
	"family/internal/repositories"
)

// UserService содержит бизнес-логику работы с пользователями
type UserService struct {
	userRepo *repositories.UserRepository
}

// NewUserService создает новый экземпляр сервиса
func NewUserService(userRepo *repositories.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// CreateUser создает нового пользователя с валидацией
func (s *UserService) CreateUser(name, email string) (*models.User, error) {
	// Валидация бизнес-правил
	if name == "" {
		return nil, errors.New("name is required")
	}
	if email == "" {
		return nil, errors.New("email is required")
	}

	// Проверяем уникальность email
	existingUser, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("email already exists")
	}

	// Создаем пользователя
	user := &models.User{
		Name:  name,
		Email: email,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByID возвращает пользователя по ID
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	if id == 0 {
		return nil, errors.New("invalid user ID")
	}
	return s.userRepo.FindByID(id)
}

// UpdateUser обновляет данные пользователя
func (s *UserService) UpdateUser(id uint, name, email string) (*models.User, error) {
	// Находим пользователя
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// Если меняем email - проверяем уникальность
	if email != user.Email {
		existingUser, err := s.userRepo.FindByEmail(email)
		if err != nil {
			return nil, err
		}
		if existingUser != nil {
			return nil, errors.New("email already exists")
		}
		user.Email = email
	}

	// Обновляем имя
	user.Name = name

	// Сохраняем изменения
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

// DeleteUser удаляет пользователя
func (s *UserService) DeleteUser(id uint) error {
	if id == 0 {
		return errors.New("invalid user ID")
	}
	return s.userRepo.Delete(id)
}

// GetAllUsers возвращает список пользователей с пагинацией
func (s *UserService) GetAllUsers(page, limit int) ([]models.User, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit
	return s.userRepo.FindAll(limit, offset)
}