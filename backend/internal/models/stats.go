package models

import (
	"time"

	"gorm.io/gorm"
)

type QuizStat struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	QuizID           uint       `gorm:"not null;index" json:"quizID"`
	StartedAt        time.Time  `gorm:"not null" json:"startedAt"`
	FinishedAt       *time.Time `json:"finishedAt"`
	CorrectAnswers   int        `gorm:"not null;default:0" json:"correctAnswers"`
	IncorrectAnswers int        `gorm:"not null;default:0" json:"incorrectAnswers"`
}
