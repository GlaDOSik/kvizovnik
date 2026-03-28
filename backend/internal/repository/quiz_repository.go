package repository

import (
	"github.com/ludek/kvizovnik/internal/models"
	"gorm.io/gorm"
)

type QuizRepository struct {
	db *gorm.DB
}

func NewQuizRepository(db *gorm.DB) *QuizRepository {
	return &QuizRepository{db: db}
}

func (r *QuizRepository) Create(quiz *models.Quiz) error {
	folders := quiz.Folders
	quiz.Folders = nil
	if err := r.db.Create(quiz).Error; err != nil {
		return err
	}
	for _, f := range folders {
		if err := r.db.Exec("INSERT INTO quiz_folders (quiz_id, folder_id) VALUES (?, ?)", quiz.ID, f.ID).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *QuizRepository) GetAll() ([]models.Quiz, error) {
	var quizzes []models.Quiz
	err := r.db.Find(&quizzes).Error
	return quizzes, err
}

func (r *QuizRepository) GetByID(id uint) (*models.Quiz, error) {
	var quiz models.Quiz
	err := r.db.Preload("Questions.Answers").
		Preload("Questions.Gaps.Choices").
		Preload("Configs").
		Preload("Folder").
		Preload("Folders").
		First(&quiz, id).Error
	return &quiz, err
}

func (r *QuizRepository) Update(quiz *models.Quiz) error {
	return r.db.Save(quiz).Error
}

func (r *QuizRepository) Delete(id uint) error {
	return r.db.Delete(&models.Quiz{}, id).Error
}

// FullUpdate replaces a quiz's top-level fields, all questions (with answers/gaps/choices),
// and all configs inside a single transaction. Returns the reloaded quiz.
func (r *QuizRepository) FullUpdate(quiz *models.Quiz) (*models.Quiz, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		// Update top-level quiz fields
		if err := tx.Model(&models.Quiz{}).Where("id = ?", quiz.ID).Updates(map[string]interface{}{
			"name":      quiz.Name,
			"type":      string(quiz.Type),
			"folder_id": quiz.FolderID,
		}).Error; err != nil {
			return err
		}

		// Replace folder associations (many-to-many via quiz_folders)
		if err := tx.Exec("DELETE FROM quiz_folders WHERE quiz_id = ?", quiz.ID).Error; err != nil {
			return err
		}
		for _, f := range quiz.Folders {
			if err := tx.Exec("INSERT INTO quiz_folders (quiz_id, folder_id) VALUES (?, ?)", quiz.ID, f.ID).Error; err != nil {
				return err
			}
		}

		// Collect existing question IDs so we can delete their children first
		var existingQIDs []uint
		if err := tx.Model(&models.Question{}).Where("quiz_id = ?", quiz.ID).Pluck("id", &existingQIDs).Error; err != nil {
			return err
		}
		if len(existingQIDs) > 0 {
			var gapIDs []uint
			if err := tx.Model(&models.Gap{}).Where("question_id IN ?", existingQIDs).Pluck("id", &gapIDs).Error; err != nil {
				return err
			}
			if len(gapIDs) > 0 {
				if err := tx.Where("gap_id IN ?", gapIDs).Delete(&models.GapChoice{}).Error; err != nil {
					return err
				}
				if err := tx.Where("question_id IN ?", existingQIDs).Delete(&models.Gap{}).Error; err != nil {
					return err
				}
			}
			if err := tx.Where("question_id IN ?", existingQIDs).Delete(&models.Answer{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id IN ?", existingQIDs).Delete(&models.Question{}).Error; err != nil {
				return err
			}
		}

		// Insert incoming questions fresh (reset IDs so GORM inserts new rows)
		for i := range quiz.Questions {
			q := &quiz.Questions[i]
			q.ID = 0
			q.QuizID = quiz.ID
			for j := range q.Answers {
				q.Answers[j].ID = 0
				q.Answers[j].QuestionID = 0
			}
			for j := range q.Gaps {
				q.Gaps[j].ID = 0
				q.Gaps[j].QuestionID = 0
				for k := range q.Gaps[j].Choices {
					q.Gaps[j].Choices[k].ID = 0
					q.Gaps[j].Choices[k].GapID = 0
				}
			}
			if err := tx.Create(q).Error; err != nil {
				return err
			}
		}

		// Upsert configs by key; delete keys no longer in the payload
		incomingKeys := make([]string, 0, len(quiz.Configs))
		for i := range quiz.Configs {
			cfg := &quiz.Configs[i]
			cfg.QuizID = quiz.ID
			incomingKeys = append(incomingKeys, cfg.Key)

			var existing models.QuizConfig
			if err := tx.Where("quiz_id = ? AND key = ?", quiz.ID, cfg.Key).Limit(1).Find(&existing).Error; err != nil {
				return err
			}
			if existing.ID == 0 {
				cfg.ID = 0
				if err := tx.Create(cfg).Error; err != nil {
					return err
				}
			} else {
				cfg.ID = existing.ID
				if err := tx.Model(&existing).Updates(map[string]interface{}{
					"value": cfg.Value,
					"type":  cfg.Type,
				}).Error; err != nil {
					return err
				}
			}
		}
		// Remove configs whose keys are no longer present
		if len(incomingKeys) > 0 {
			if err := tx.Where("quiz_id = ? AND key NOT IN ?", quiz.ID, incomingKeys).Delete(&models.QuizConfig{}).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Where("quiz_id = ?", quiz.ID).Delete(&models.QuizConfig{}).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetByID(quiz.ID)
}

type QuizConfigRepository struct {
	db *gorm.DB
}

func NewQuizConfigRepository(db *gorm.DB) *QuizConfigRepository {
	return &QuizConfigRepository{db: db}
}

func (r *QuizConfigRepository) Set(quizID uint, key, value, valueType string) error {
	var cfg models.QuizConfig
	err := r.db.Where("quiz_id = ? AND key = ?", quizID, key).First(&cfg).Error
	if err == gorm.ErrRecordNotFound {
		return r.db.Create(&models.QuizConfig{QuizID: quizID, Key: key, Value: value, Type: valueType}).Error
	}
	cfg.Value = value
	cfg.Type = valueType
	return r.db.Save(&cfg).Error
}

func (r *QuizConfigRepository) GetByQuiz(quizID uint) ([]models.QuizConfig, error) {
	var configs []models.QuizConfig
	err := r.db.Where("quiz_id = ?", quizID).Find(&configs).Error
	return configs, err
}
