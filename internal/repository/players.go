package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"projectAPI/internal/model"
)

// Константы ошибок
var (
	ErrPlayersNotFound = errors.New("игроки не найдены")
	ErrSavePlayers     = errors.New("ошибка при сохранении игроков")
)

type PlayerRepository interface {
	GetPlayers(clubID int) ([]model.Player, error)
	SavePlayers(clubID int, players []model.Player) error
}

type playerRepo struct {
	db *sql.DB
}

func NewPlayerRepo(db *sql.DB) PlayerRepository {
	return &playerRepo{db: db}
}

func (r *playerRepo) GetPlayers(clubID int) ([]model.Player, error) {
	rows, err := r.db.Query(
		"SELECT id, club_id, name, age, nationality, position FROM players WHERE club_id=$1",
		clubID,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPlayersNotFound, err)
	}
	defer rows.Close()

	var result []model.Player
	for rows.Next() {
		var p model.Player
		if err := rows.Scan(&p.ID, &p.ClubID, &p.Name, &p.Age, &p.Nationality, &p.Position); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrPlayersNotFound, err)
		}
		result = append(result, p)
	}

	if len(result) == 0 {
		return nil, ErrPlayersNotFound
	}

	return result, nil
}

func (r *playerRepo) SavePlayers(clubID int, players []model.Player) error {
	for _, p := range players {
		_, err := r.db.Exec(
			"INSERT INTO players(club_id,name,age,nationality,position) VALUES($1,$2,$3,$4,$5)",
			clubID, p.Name, p.Age, p.Nationality, p.Position,
		)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrSavePlayers, err)
		}
	}
	return nil
}
