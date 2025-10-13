package frontend

import (
	"github.com/OrazKhairulla/playbook-crud/internal/model"
)

type PlaybookUsecase interface {
	Create(pb *model.Playbook) (*model.Playbook, error)
	GetAll() ([]*model.Playbook, error)
	GetByID(id string) (*model.Playbook, error)
	Update(pb *model.Playbook) (*model.Playbook, error)
	Delete(id string) error
}
