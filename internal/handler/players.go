package handler

import (
	"net/http"
	"strconv"

	"projectAPI/internal/model"
	"projectAPI/internal/service"

	"github.com/gin-gonic/gin"
)

// Для swagger, без ипорта библиотека почему то не работали
var _ = model.Match{}
var _ = model.Club{}
var _ = model.Player{}

// Для ошибок
const (
	ErrBadRequestPlayers = "Неправильные параметры запроса"
	ErrNotFoundPlayers   = "Клуб не найден в БД"
	ErrInternalPlayers   = "Ошибка сервера или API"
)

type PlayerHandler struct {
	svc service.PlayerService
}

func NewPlayerHandler(svc service.PlayerService) *PlayerHandler {
	return &PlayerHandler{svc: svc}
}

// GetPlayers godoc
// @Summary      Получить список игроков клуба
// @Description  Возвращает список игроков. Если они есть в БД — берёт из БД, иначе запрашивает через API и сохраняет.
// @Tags         players
// @Produce      json
// @Param        club_id    query     int     true   "ID клуба"
// @Param        club_name  query     string  true   "Название клуба"
// @Success      200        {array}   model.Player "Список игроков клуба"
// @Failure      400        {object}  map[string]string "Неправильные параметры запроса"
// @Failure      404        {object}  map[string]string "Клуб не найден в БД"
// @Failure      500        {object}  map[string]string "Ошибка сервера или API"
// @Router       /players [get]
func (h *PlayerHandler) GetPlayers(c *gin.Context) {
	clubIDStr := c.Query("club_id")
	clubName := c.Query("club_name")

	if clubIDStr == "" || clubName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrBadRequestPlayers})
		return
	}

	clubID, err := strconv.Atoi(clubIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrBadRequestPlayers})
		return
	}

	players, err := h.svc.GetPlayers(clubID, clubName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrInternalPlayers})
		return
	}

	if len(players) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": ErrNotFoundPlayers})
		return
	}

	c.JSON(http.StatusOK, players)
}
