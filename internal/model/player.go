package model

type Player struct {
	ID          int    `json:"id"`
	ClubID      int    `json:"club_id"`
	Name        string `json:"name"`
	Age         int    `json:"age"`
	Nationality string `json:"nationality"`
	Position    string `json:"position"`
}
