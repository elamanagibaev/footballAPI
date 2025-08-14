package service

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"projectAPI/internal/model"
	"projectAPI/internal/repository"
)

// Константы ошибок
var (
	ErrPlayersNotFound = fmt.Errorf("игроки не найдены")
	ErrSavePlayers     = fmt.Errorf("ошибка при сохранении игроков")
	ErrAPIReques       = fmt.Errorf("ошибка запроса к API")
)

type PlayerService interface {
	GetPlayers(clubID int, clubName string) ([]model.Player, error)
}

type playerService struct {
	repo    repository.PlayerRepository
	apiKey  string
	apiHost string
}

func NewPlayerService(repo repository.PlayerRepository, apiKey, apiHost string) PlayerService {
	return &playerService{repo: repo, apiKey: apiKey, apiHost: apiHost}
}

func (s *playerService) GetPlayers(clubID int, clubName string) ([]model.Player, error) {
	players, err := s.repo.GetPlayers(clubID)
	if err == nil && len(players) > 0 {
		return players, nil
	}

	url := fmt.Sprintf("https://%s/v3/players?team=%d&season=2023", s.apiHost, clubID)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Add("X-RapidAPI-Key", s.apiKey)
	req.Header.Add("X-RapidAPI-Host", s.apiHost)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAPIRequest, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAPIRequest, err)
	}

	var apiResp struct {
		Response []struct {
			Player struct {
				Name        string `json:"name"`
				Age         int    `json:"age"`
				Nationality string `json:"nationality"`
				Position    string `json:"position"`
			} `json:"player"`
		} `json:"response"`
	}

	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAPIRequest, err)
	}

	if len(apiResp.Response) == 0 {
		return nil, ErrPlayersNotFound
	}

	var newPlayers []model.Player
	for _, p := range apiResp.Response {
		newPlayers = append(newPlayers, model.Player{
			ClubID:      clubID,
			Name:        p.Player.Name,
			Age:         p.Player.Age,
			Nationality: p.Player.Nationality,
			Position:    p.Player.Position,
		})
	}

	if err := s.repo.SavePlayers(clubID, newPlayers); err != nil {
		log.Printf("%v: %v", ErrSavePlayers, err)
	}

	return newPlayers, nil
}
