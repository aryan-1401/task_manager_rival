package repository

import (
	"task-manager/config"
	"task-manager/models"

	"gorm.io/gorm"
)

type TaskRepository interface {
	Create(task *models.Task) error
	GetAll(statusFilter string, search string, limit int, offset int) ([]models.Task, error)
	GetByID(id uint) (*models.Task, error)
	Update(task *models.Task) error
	Delete(id uint) error
}

type taskRepositoryImpl struct {
	db *gorm.DB
}

func NewTaskRepository() TaskRepository {
	return &taskRepositoryImpl{db: config.DB}
}

func (r *taskRepositoryImpl) Create(task *models.Task) error {
	return r.db.Create(task).Error
}

func (r *taskRepositoryImpl) GetAll(statusFilter string, search string, limit int, offset int) ([]models.Task, error) {
	var tasks []models.Task
	query := r.db.Model(&models.Task{})

	if statusFilter != "" {
		query = query.Where("status = ?", statusFilter)
	}
	if search != "" {
		query = query.Where("title ILIKE ?", "%"+search+"%")
	}

	err := query.Limit(limit).Offset(offset).Order("created_at desc").Find(&tasks).Error
	return tasks, err
}

func (r *taskRepositoryImpl) GetByID(id uint) (*models.Task, error) {
	var task models.Task
	err := r.db.First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *taskRepositoryImpl) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

func (r *taskRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&models.Task{}, id).Error
}
