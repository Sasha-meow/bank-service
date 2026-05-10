package repository

import (
	"bank-service/internal/constant"
	"bank-service/internal/model"
	"database/sql"
	"errors"
	"fmt"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create создает пользователя
func (repo *UserRepository) Create(user *model.User) error {
	query := `INSERT INTO users (email, username, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING id, created_at`

	err := repo.db.QueryRow(query, user.Email, user.Username, user.PasswordHash, user.Role).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return fmt.Errorf("error creating user: %w", err)
	}

	return nil
}

// GetByID возвращает пользователя по id
func (repo *UserRepository) GetByID(id int64) (*model.User, error) {
	query := `SELECT id, email, username, password_hash, role, created_at FROM users WHERE id = $1`

	var user model.User

	err := repo.db.QueryRow(query, id).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.Role, &user.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("error getting user: %w", err)
	}

	return &user, nil
}

// GetByUsername возвращает пользователя по username
func (repo *UserRepository) GetByUsername(username string) (*model.User, error) {
	query := `SELECT id, email, username, password_hash, role, created_at FROM users WHERE username = $1`
	var user model.User

	err := repo.db.QueryRow(query, username).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.Role, &user.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("error getting user: %w", err)
	}

	return &user, nil
}

// ExistsByUsername проверяет, есть ли в БД пользователь с переданным username
func (repo *UserRepository) ExistsByUsername(username string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`

	var exists bool
	err := repo.db.QueryRow(query, username).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("error checking if user exists: %w", err)
	}

	return exists, nil
}

// ExistsByEmail проверяет, есть ли в БД пользователь с переданным email
func (repo *UserRepository) ExistsByEmail(email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool
	err := repo.db.QueryRow(query, email).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("error checking if user exists: %w", err)
	}

	return exists, nil
}

// ExistsAdmin проверяет, есть ли в БД админ
func (repo *UserRepository) ExistsAdmin() (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE role = $1)`

	var exists bool
	err := repo.db.QueryRow(query, constant.RoleAdmin).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("error checking admin exists: %w", err)
	}

	return exists, nil
}

// GetAll возвращает всех пользователей
func (repo *UserRepository) GetAll() ([]*model.User, error) {
	query := `SELECT id, email, username, password_hash, role, created_at FROM users WHERE role = $1 ORDER BY id`

	rows, err := repo.db.Query(query, constant.RoleUser)
	if err != nil {
		return nil, fmt.Errorf("error getting users: %w", err)
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		var user model.User
		err := rows.Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.Role, &user.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("error scanning users: %w", err)
		}
		users = append(users, &user)
	}

	return users, nil
}
