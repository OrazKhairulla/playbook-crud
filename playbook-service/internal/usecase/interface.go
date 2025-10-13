package usecase

import (
	"github.com/OrazKhairulla/playbook-crud/internal/model"
)

type PlaybookRepo interface {
	Create(pb *model.Playbook) error
	GetAll() ([]*model.Playbook, error)
	GetByID(id string) (*model.Playbook, error)
	Update(pb *model.Playbook) error
	Delete(id string) error
}
