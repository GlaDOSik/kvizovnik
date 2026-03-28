package handlers

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/ludek/kvizovnik/internal/models"
	"github.com/ludek/kvizovnik/internal/repository"
)

type QuizHandler struct {
	quizRepo   *repository.QuizRepository
	statsRepo  *repository.StatsRepository
	configRepo *repository.QuizConfigRepository
}

func NewQuizHandler(
	quizRepo *repository.QuizRepository,
	statsRepo *repository.StatsRepository,
	configRepo *repository.QuizConfigRepository,
) *QuizHandler {
	return &QuizHandler{quizRepo: quizRepo, statsRepo: statsRepo, configRepo: configRepo}
}

// List godoc
// @Summary      List all quizzes
// @Tags         quizzes
// @Produce      json
// @Success      200  {array}   models.Quiz
// @Failure      500  {object}  fiber.Error
// @Router       /quizzes [get]
func (h *QuizHandler) List(c *fiber.Ctx) error {
	quizzes, err := h.quizRepo.GetAll()
	if err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(quizzes)
}

// Get godoc
// @Summary      Get a quiz by ID
// @Tags         quizzes
// @Produce      json
// @Param        id   path      int  true  "Quiz ID"
// @Success      200  {object}  models.Quiz
// @Failure      400  {object}  fiber.Error
// @Failure      404  {object}  fiber.Error
// @Router       /quizzes/{id} [get]
func (h *QuizHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.ErrBadRequest
	}
	quiz, err := h.quizRepo.GetByID(uint(id))
	if err != nil {
		return fiber.ErrNotFound
	}
	return c.JSON(quiz)
}

// Create godoc
// @Summary      Create a quiz
// @Tags         quizzes
// @Accept       json
// @Produce      json
// @Param        quiz  body      models.Quiz  true  "Quiz payload"
// @Success      201   {object}  models.Quiz
// @Failure      400   {object}  fiber.Error
// @Failure      500   {object}  fiber.Error
// @Router       /quizzes [post]
func (h *QuizHandler) Create(c *fiber.Ctx) error {
	var quiz models.Quiz
	if err := c.BodyParser(&quiz); err != nil {
		return fiber.ErrBadRequest
	}
	if quiz.Name == "" || quiz.Type == "" {
		return fiber.ErrBadRequest
	}
	quiz.ID = 0
	if err := h.quizRepo.Create(&quiz); err != nil {
		return fiber.ErrInternalServerError
	}
	return c.Status(fiber.StatusCreated).JSON(quiz)
}

// Update godoc
// @Summary      Update a quiz
// @Tags         quizzes
// @Accept       json
// @Produce      json
// @Param        id    path      int          true  "Quiz ID"
// @Param        quiz  body      models.Quiz  true  "Quiz payload"
// @Success      200   {object}  models.Quiz
// @Failure      400   {object}  fiber.Error
// @Failure      500   {object}  fiber.Error
// @Router       /quizzes/{id} [put]
func (h *QuizHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.ErrBadRequest
	}
	var quiz models.Quiz
	if err := c.BodyParser(&quiz); err != nil {
		return fiber.ErrBadRequest
	}
	if quiz.Name == "" {
		return fiber.ErrBadRequest
	}
	quiz.ID = uint(id)
	updated, err := h.quizRepo.FullUpdate(&quiz)
	if err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(updated)
}

// Delete godoc
// @Summary      Delete a quiz
// @Tags         quizzes
// @Param        id   path      int  true  "Quiz ID"
// @Success      204
// @Failure      400  {object}  fiber.Error
// @Failure      500  {object}  fiber.Error
// @Router       /quizzes/{id} [delete]
func (h *QuizHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.ErrBadRequest
	}
	if err := h.quizRepo.Delete(uint(id)); err != nil {
		return fiber.ErrInternalServerError
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// GetStats godoc
// @Summary      Get stats for a quiz
// @Tags         quizzes
// @Produce      json
// @Param        id   path      int  true  "Quiz ID"
// @Success      200  {array}   models.QuizStat
// @Failure      400  {object}  fiber.Error
// @Failure      500  {object}  fiber.Error
// @Router       /quizzes/{id}/stats [get]
func (h *QuizHandler) GetStats(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.ErrBadRequest
	}
	stats, err := h.statsRepo.GetByQuiz(uint(id))
	if err != nil {
		return fiber.ErrInternalServerError
	}
	return c.JSON(stats)
}

// CreateStat godoc
// @Summary      Record a completed quiz attempt
// @Tags         quizzes
// @Accept       json
// @Produce      json
// @Param        id    path      int              true  "Quiz ID"
// @Param        stat  body      models.QuizStat  true  "Stat payload"
// @Success      201   {object}  models.QuizStat
// @Failure      400   {object}  fiber.Error
// @Failure      500   {object}  fiber.Error
// @Router       /quizzes/{id}/stats [post]
func (h *QuizHandler) CreateStat(c *fiber.Ctx) error {
	quizID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.ErrBadRequest
	}
	var stat models.QuizStat
	if err := c.BodyParser(&stat); err != nil {
		return fiber.ErrBadRequest
	}
	stat.ID = 0
	stat.QuizID = uint(quizID)
	if stat.StartedAt.IsZero() {
		stat.StartedAt = time.Now()
	}
	if err := h.statsRepo.Create(&stat); err != nil {
		return fiber.ErrInternalServerError
	}
	return c.Status(fiber.StatusCreated).JSON(stat)
}
