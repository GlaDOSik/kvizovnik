package repository

import (
	"github.com/ludek/kvizovnik/internal/models"
	"gorm.io/gorm"
)

type StatsRepository struct {
	db *gorm.DB
}

func NewStatsRepository(db *gorm.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

func (r *StatsRepository) Create(stat *models.QuizStat) error {
	return r.db.Create(stat).Error
}

func (r *StatsRepository) Update(stat *models.QuizStat) error {
	return r.db.Save(stat).Error
}

func (r *StatsRepository) GetByQuiz(quizID uint) ([]models.QuizStat, error) {
	var stats []models.QuizStat
	err := r.db.Where("quiz_id = ?", quizID).Order("started_at DESC").Find(&stats).Error
	return stats, err
}

func (r *StatsRepository) GetByID(id uint) (*models.QuizStat, error) {
	var stat models.QuizStat
	err := r.db.First(&stat, id).Error
	return &stat, err
}
