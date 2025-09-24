package repository

import (
	"oauth2-service/internal/models"

	"gorm.io/gorm"
)

type ClientRepository interface {
	Create(client *models.Client) error
	GetByID(id string) (*models.Client, error)
	GetByClientID(clientID string) (*models.Client, error)
	Update(client *models.Client) error
	Delete(id string) error
	List(limit, offset int) ([]*models.Client, error)
}

type clientRepository struct {
	db *gorm.DB
}

func NewClientRepository(db *gorm.DB) ClientRepository {
	return &clientRepository{db: db}
}

func (r *clientRepository) Create(client *models.Client) error {
	return r.db.Create(client).Error
}

func (r *clientRepository) GetByID(id string) (*models.Client, error) {
	var client models.Client
	err := r.db.Where("id = ?", id).First(&client).Error
	if err != nil {
		return nil, err
	}
	return &client, nil
}

func (r *clientRepository) GetByClientID(clientID string) (*models.Client, error) {
	var client models.Client
	err := r.db.Where("id = ?", clientID).First(&client).Error
	if err != nil {
		return nil, err
	}
	return &client, nil
}

func (r *clientRepository) Update(client *models.Client) error {
	return r.db.Save(client).Error
}

func (r *clientRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&models.Client{}).Error
}

func (r *clientRepository) List(limit, offset int) ([]*models.Client, error) {
	var clients []*models.Client
	err := r.db.Limit(limit).Offset(offset).Find(&clients).Error
	return clients, err
}