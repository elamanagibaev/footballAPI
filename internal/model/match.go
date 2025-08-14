package model

type Match struct {
	ID        int    `json:"id"`
	ClubID    int    `json:"club_id"`
	MatchDate string `json:"match_date"`
	HomeTeam  string `json:"home_team"`
	AwayTeam  string `json:"away_team"`
	Score     string `json:"score"`
}
