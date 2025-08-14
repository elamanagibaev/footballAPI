package handler

import (
	"net/http"
	"strconv"

	"projectAPI/internal/model"
	"projectAPI/internal/service"

	"github.com/gin-gonic/gin"
)

// Для swagger
var _ = model.Match{}
var _ = model.Club{}
var _ = model.Player{}

// Для ошибок
const (
	ErrBadRequestMatches = "Неправильные параметры запроса"
	ErrNotFoundMatches   = "Клуб не найден в БД"
	ErrInternalMatches   = "Ошибка сервера или API"
)

type MatchHandler struct {
	svc service.MatchService
}

func NewMatchHandler(svc service.MatchService) *MatchHandler {
	return &MatchHandler{svc: svc}
}

// GetMatches godoc
// @Summary      Получить список матчей клуба
// @Description  Возвращает список матчей клуба. Можно фильтровать по типу (?type=next или ?type=last).
//
//	Если данные есть в БД — берёт из базы, иначе запрашивает через API и сохраняет.
//
// @Tags         matches
// @Produce      json
// @Param        club_id    query     int     true   "ID клуба"
// @Param        club_name  query     string  true   "Название клуба"
// @Param        type       query     string  false  "Тип матчей: next (следующие) или last (прошедшие)"
// @Success      200        {array}   model.Match "Список матчей клуба"
// @Failure      400        {object}  map[string]string "Неправильные параметры запроса"
// @Failure      404        {object}  map[string]string "Клуб не найден в БД"
// @Failure      500        {object}  map[string]string "Ошибка сервера или API"
// @Router       /matches [get]
func (h *MatchHandler) GetMatches(c *gin.Context) {
	clubIDStr := c.Query("club_id")
	clubName := c.Query("club_name")

	if clubIDStr == "" || clubName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrBadRequestMatches})
		return
	}

	clubID, err := strconv.Atoi(clubIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrBadRequestMatches})
		return
	}

	matches, err := h.svc.GetMatches(clubID, clubName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrInternalMatches})
		return
	}

	if len(matches) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": ErrNotFoundMatches})
		return
	}

	c.JSON(http.StatusOK, matches)
}
