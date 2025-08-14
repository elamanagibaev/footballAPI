package handler

import (
	"net/http"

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
	ErrBadRequest  = "Неправильный запрос, например пустое название клуба"
	ErrNotFound    = "Клуб не найден в БД"
	ErrInternal    = "Внутренняя ошибка сервера"
	MsgClubDeleted = "Клуб удалён"
)

type ClubHandler struct {
	svc service.ClubService
}

func NewClubHandler(svc service.ClubService) *ClubHandler {
	return &ClubHandler{svc: svc}
}

// GetClub godoc
// @Summary      Получить информацию о футбольном клубе
// @Description  Возвращает JSON с информацией о клубе.
//
//	Если клуб есть в БД — берёт из БД, иначе запрашивает через API, сохраняет и возвращает.
//
// @Tags         club
// @Produce      json
// @Param        name  path      string  true  "Название клуба"
// @Success      200   {object}  model.Club "Данные клуба в JSON"
// @Failure      400   {object}  map[string]string "Неправильный запрос, например пустое название клуба"
// @Failure      404   {object}  map[string]string "Клуб не найден в БД"
// @Failure      500   {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /club/{name} [get]
func (h *ClubHandler) GetClub(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrBadRequest})
		return
	}

	club, err := h.svc.GetClubInfo(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrInternal})
		return
	}
	c.JSON(http.StatusOK, club)
}

// DeleteClub godoc
// @Summary      Удалить клуб
// @Description  Удаляет клуб из базы данных по его названию.
// @Tags         club
// @Produce      json
// @Param        name  path      string  true  "Название клуба"
// @Success      200   {object}  map[string]string "Клуб успешно удалён"
// @Failure      400   {object}  map[string]string "Название клуба пустое"
// @Failure      404   {object}  map[string]string "Клуб не найден в базе"
// @Failure      500   {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /club/{name} [delete]
func (h *ClubHandler) DeleteClub(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrBadRequest})
		return
	}

	if err := h.svc.DeleteClub(name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrInternal})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": MsgClubDeleted})
}
