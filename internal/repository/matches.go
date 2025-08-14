package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"projectAPI/internal/model"
)

// Константы ошибок
var (
	ErrMatchesNotFound = errors.New("матчи не найдены")
	ErrSaveMatches     = errors.New("ошибка при сохранении матчей")
)

type MatchRepository interface {
	GetMatches(clubID int) ([]model.Match, error)
	SaveMatches(clubID int, matches []model.Match) error
}

type matchRepo struct {
	db *sql.DB
}

func NewMatchRepo(db *sql.DB) MatchRepository {
	return &matchRepo{db: db}
}

func (r *matchRepo) GetMatches(clubID int) ([]model.Match, error) {
	rows, err := r.db.Query(
		"SELECT id, club_id, match_date, home_team, away_team, score FROM matches WHERE club_id=$1 ORDER BY match_date DESC",
		clubID,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMatchesNotFound, err)
	}
	defer rows.Close()

	var result []model.Match
	for rows.Next() {
		var m model.Match
		if err := rows.Scan(&m.ID, &m.ClubID, &m.MatchDate, &m.HomeTeam, &m.AwayTeam, &m.Score); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrMatchesNotFound, err)
		}
		result = append(result, m)
	}

	if len(result) == 0 {
		return nil, ErrMatchesNotFound
	}

	return result, nil
}

func (r *matchRepo) SaveMatches(clubID int, matches []model.Match) error {
	for _, m := range matches {
		_, err := r.db.Exec(
			"INSERT INTO matches(club_id, match_date, home_team, away_team, score) VALUES($1,$2,$3,$4,$5)",
			clubID, m.MatchDate, m.HomeTeam, m.AwayTeam, m.Score,
		)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrSaveMatches, err)
		}
	}
	return nil
}
