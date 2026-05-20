package repository_impl

import (
	"context"
	"database/sql"
	"jonathangunawan30/threadly/internal/model"
	"jonathangunawan30/threadly/internal/repository"

	"github.com/sirupsen/logrus"
)

type UserRepositoryImpl struct {
	log *logrus.Logger
}

func NewUserRepository(log *logrus.Logger) repository.UserRepository {
	return &UserRepositoryImpl{log: log}
}

func (u *UserRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, user *model.User) (*model.User, error) {
	query := "INSERT INTO users (name, email, password) VALUES (?,?,?)"

	result, err := tx.ExecContext(ctx, query, user.Name, user.Email, user.Password)
	if err != nil {
		u.log.Errorf("failed to exec context: %v", err)
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		u.log.Errorf("failed to get last insert id: %v", err)
		return nil, err
	}

	user.ID = int(id)

	return user, nil
}

func (u *UserRepositoryImpl) GetAll(ctx context.Context, tx *sql.Tx) ([]*model.User, error) {
	query := "SELECT id, name, email FROM users"

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		u.log.Errorf("failed to query: %v", err)
		return nil, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		user := &model.User{}

		err = rows.Scan(&user.ID, &user.Name, &user.Email)
		if err != nil {
			u.log.Errorf("failed to scan a row: %v", err)
			return nil, err
		}

		users = append(users, user)
	}

	return users, nil
}

func (u *UserRepositoryImpl) FindByEmail(ctx context.Context, tx *sql.Tx, email string) (*model.User, error) {
	query := "SELECT id, name, email FROM users WHERE email = ?"

	rows, err := tx.QueryContext(ctx, query, email)
	if err != nil {
		u.log.Errorf("failed to query by email: %v", err)
		return nil, err
	}
	defer rows.Close()

	user := &model.User{}
	if rows.Next() {
		err = rows.Scan(&user.ID, &user.Name, &user.Email)
		if err != nil {
			u.log.Errorf("failed to scan a row: %v", err)
			return nil, err
		}
		return user, nil
	}

	return nil, nil
}
