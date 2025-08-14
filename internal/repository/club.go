package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"projectAPI/internal/model"
)

// Константы ошибок
var (
	ErrClubNotFound = errors.New("клуб не найден")
	ErrSaveClub     = errors.New("ошибка при сохранении клуба")
	ErrDeleteClub   = errors.New("ошибка при удалении клуба")
)

type ClubRepository interface {
	GetClub(name string) (*model.Club, error)
	SaveClub(club *model.Club) error
	DeleteClub(name string) error
}

type clubRepo struct {
	db *sql.DB
}

func NewClubRepo(db *sql.DB) ClubRepository {
	return &clubRepo{db: db}
}

func (r *clubRepo) GetClub(name string) (*model.Club, error) {
	var c model.Club
	err := r.db.QueryRow("SELECT id, name, data FROM clubs WHERE name=$1", name).Scan(&c.ID, &c.Name, &c.Data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClubNotFound
		}
		return nil, fmt.Errorf("%w: %v", ErrClubNotFound, err)
	}
	return &c, nil
}

func (r *clubRepo) SaveClub(club *model.Club) error {
	_, err := r.db.Exec(
		"INSERT INTO clubs(name, data) VALUES($1,$2) ON CONFLICT(name) DO UPDATE SET data=$2",
		club.Name, club.Data,
	)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSaveClub, err)
	}
	return nil
}

func (r *clubRepo) DeleteClub(name string) error {
	res, err := r.db.Exec("DELETE FROM clubs WHERE name=$1", name)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDeleteClub, err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("%w: '%s'", ErrClubNotFound, name)
	}
	return nil
}
