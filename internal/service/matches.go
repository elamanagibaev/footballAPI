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
	ErrMatchesNotFound = fmt.Errorf("матчи не найдены")
	ErrSaveMatches     = fmt.Errorf("ошибка при сохранении матчей")
	ErrAPIRequest      = fmt.Errorf("ошибка запроса к API")
)

type MatchService interface {
	GetMatches(clubID int, clubName string) ([]model.Match, error)
}

type matchService struct {
	repo    repository.MatchRepository
	apiKey  string
	apiHost string
}

func NewMatchService(repo repository.MatchRepository, apiKey, apiHost string) MatchService {
	return &matchService{repo: repo, apiKey: apiKey, apiHost: apiHost}
}

func (s *matchService) GetMatches(clubID int, clubName string) ([]model.Match, error) {
	matches, err := s.repo.GetMatches(clubID)
	if err == nil && len(matches) > 0 {
		return matches, nil
	}

	url := fmt.Sprintf("https://%s/v3/fixtures?team=%s", s.apiHost, clubName)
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
			Teams struct {
				Home struct{ Name string } `json:"home"`
				Away struct{ Name string } `json:"away"`
			} `json:"teams"`
			Fixture struct {
				Date string `json:"date"`
			} `json:"fixture"`
		} `json:"response"`
	}

	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAPIRequest, err)
	}

	if len(apiResp.Response) == 0 {
		return nil, ErrMatchesNotFound
	}

	var newMatches []model.Match
	for _, m := range apiResp.Response {
		newMatches = append(newMatches, model.Match{
			ClubID:    clubID,
			MatchDate: m.Fixture.Date,
			HomeTeam:  m.Teams.Home.Name,
			AwayTeam:  m.Teams.Away.Name,
		})
	}

	if err := s.repo.SaveMatches(clubID, newMatches); err != nil {
		log.Printf("%v: %v", ErrSaveMatches, err)
	}

	return newMatches, nil
}
