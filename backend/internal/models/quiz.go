package models

import (
	"time"

	"gorm.io/gorm"
)

type QuizType string

const (
	QuizTypeStandard QuizType = "standard"
	QuizTypeCross    QuizType = "cross"
)

type Quiz struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	Name      string       `gorm:"not null" json:"name"`
	Type      QuizType     `gorm:"not null" json:"type"`
	Questions []Question   `gorm:"foreignKey:QuizID" json:"questions,omitempty"`
	Configs   []QuizConfig `gorm:"foreignKey:QuizID" json:"configs,omitempty"`
	Stats     []QuizStat   `gorm:"foreignKey:QuizID" json:"stats,omitempty"`
	// For cross quiz - source image folders (many-to-many, supersedes FolderID)
	FolderID *uint    `gorm:"index" json:"folderID"`
	Folder   *Folder  `gorm:"foreignKey:FolderID" json:"folder,omitempty"`
	Folders  []Folder `gorm:"many2many:quiz_folders;" json:"folders,omitempty"`
}

type QuizConfig struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	QuizID uint   `gorm:"not null;index" json:"quizID"`
	Key    string `gorm:"not null" json:"key"`
	Value  string `gorm:"not null" json:"value"`
	Type   string `gorm:"not null" json:"type"` // "string", "int", "bool"
}

type QuestionType string

const (
	QuestionTypeText  QuestionType = "text"
	QuestionTypeImage QuestionType = "image"
	QuestionTypeGaps  QuestionType = "gaps"
)

type AnswerType string

const (
	AnswerTypeText  AnswerType = "text"
	AnswerTypeImage AnswerType = "image"
	AnswerTypeFree  AnswerType = "free"
)

type Question struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	QuizID     uint         `gorm:"not null;index" json:"quizID"`
	Type       QuestionType `gorm:"not null" json:"type"`
	Text       string       `json:"text"`
	MediaID    *uint        `gorm:"index" json:"mediaID"`
	Media      *Media       `gorm:"foreignKey:MediaID" json:"media,omitempty"`
	AnswerType AnswerType   `gorm:"not null" json:"answerType"`
	Answers    []Answer     `gorm:"foreignKey:QuestionID" json:"answers,omitempty"`
	Gaps       []Gap        `gorm:"foreignKey:QuestionID" json:"gaps,omitempty"`
}

type Answer struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	QuestionID uint   `gorm:"not null;index" json:"questionID"`
	Text       string `json:"text"`
	MediaID    *uint  `gorm:"index" json:"mediaID"`
	Media      *Media `gorm:"foreignKey:MediaID" json:"media,omitempty"`
	IsCorrect  bool   `gorm:"not null;default:false" json:"isCorrect"`
}

type Gap struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	QuestionID uint        `gorm:"not null;index" json:"questionID"`
	Position   int         `gorm:"not null" json:"position"`
	IsFreeText bool        `gorm:"not null;default:false" json:"isFreeText"`
	Choices    []GapChoice `gorm:"foreignKey:GapID" json:"choices,omitempty"`
}

type GapChoice struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	GapID     uint   `gorm:"not null;index" json:"gapID"`
	Text      string `gorm:"not null" json:"text"`
	IsCorrect bool   `gorm:"not null;default:false" json:"isCorrect"`
}
