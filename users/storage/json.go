package storage

import (
	"encoding/json"
	"os"
	"sync"

	"users/models"
)

type JSONStorage struct {
	filePath string
	users    []models.User
	mu       sync.RWMutex
	nextID   int
}

func NewJSONStorage(filePath string) (*JSONStorage, error) {
	s := &JSONStorage{
		filePath: filePath,
		users:    make([]models.User, 0),
		nextID:   1,
	}

	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	return s, nil
}

func (s *JSONStorage) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return nil
	}

	if err := json.Unmarshal(data, &s.users); err != nil {
		return err
	}

	// Находим максимальный ID для nextID
	maxID := 0
	for _, user := range s.users {
		if user.ID > maxID {
			maxID = user.ID
		}
	}
	s.nextID = maxID + 1

	return nil
}

func (s *JSONStorage) save() error {
	data, err := json.MarshalIndent(s.users, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filePath, data, 0644)
}

func (s *JSONStorage) CreateUser(user models.User) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user.ID = s.nextID
	s.nextID++

	s.users = append(s.users, user)

	if err := s.save(); err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (s *JSONStorage) GetUsers() ([]models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Возвращаем копию, чтобы не изменять оригинал
	users := make([]models.User, len(s.users))
	copy(users, s.users)

	// Удаляем пароли из ответа для безопасности
	for i := range users {
		users[i].Password = ""
	}

	return users, nil
}
