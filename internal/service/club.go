package service

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"projectAPI/internal/model"
	"projectAPI/internal/repository"
)

type ClubService interface {
	GetClubInfo(name string) (*model.Club, error)
	DeleteClub(name string) error
}

type clubService struct {
	repo    repository.ClubRepository
	apiKey  string
	apiHost string
}

func NewClubService(repo repository.ClubRepository, apiKey, apiHost string) ClubService {
	return &clubService{repo: repo, apiKey: apiKey, apiHost: apiHost}
}

func (s *clubService) GetClubInfo(name string) (*model.Club, error) {
	club, err := s.repo.GetClub(name)
	if err == nil {
		return club, nil
	}

	url := fmt.Sprintf("https://%s/v3/teams?name=%s", s.apiHost, name)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Add("X-RapidAPI-Key", s.apiKey)
	req.Header.Add("X-RapidAPI-Host", s.apiHost)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	newClub := &model.Club{Name: name, Data: string(body)}
	if err := s.repo.SaveClub(newClub); err != nil {
		log.Println("Ошибка сохранения клуба:", err)
	}

	return newClub, nil
}

func (s *clubService) DeleteClub(name string) error {
	return s.repo.DeleteClub(name)
}
