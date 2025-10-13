package usecase

import (
	"errors"
	"time"

	"github.com/OrazKhairulla/playbook-crud/internal/model"
)

var (
	ErrNotFound = errors.New("not found")
)

// PlaybookRepo defines storage operations. Implementations: Mongo, Postgres, InMemory, etc.
// type PlaybookRepo interface {
// 	Create(pb *model.Playbook) error
// 	GetAll() ([]*model.Playbook, error)
// 	GetByID(id string) (*model.Playbook, error)
// 	Update(pb *model.Playbook) error
// 	Delete(id string) error
// }

// PlaybookUsecase defines business operations
// type PlaybookUsecase interface {
// 	Create(pb *model.Playbook) (*model.Playbook, error)
// 	GetAll() ([]*model.Playbook, error)
// 	GetByID(id string) (*model.Playbook, error)
// 	Update(pb *model.Playbook) (*model.Playbook, error)
// 	Delete(id string) error
// }

type playbookUsecase struct {
	repo PlaybookRepo
}

// func NewPlaybookUsecase(r PlaybookRepo) PlaybookUsecase {
// 	return &playbookUsecase{repo: r}
// }

func (u *playbookUsecase) Create(pb *model.Playbook) (*model.Playbook, error) {
	if pb.Name == "" {
		return nil, errors.New("name is required")
	}
	if pb.Status == "" {
		pb.Status = model.StatusDraft
	}
	if pb.Tags == nil {
		pb.Tags = []string{}
	}
	pb.CreatedAt = time.Now().UTC()
	pb.UpdatedAt = pb.CreatedAt
	if err := u.repo.Create(pb); err != nil {
		return nil, err
	}
	return pb, nil
}

func (u *playbookUsecase) GetAll() ([]*model.Playbook, error) {
	return u.repo.GetAll()
}

func (u *playbookUsecase) GetByID(id string) (*model.Playbook, error) {
	pb, err := u.repo.GetByID(id)
	if err != nil {
		return nil, ErrNotFound
	}
	return pb, nil
}

func (u *playbookUsecase) Update(pb *model.Playbook) (*model.Playbook, error) {
	// Basic validation
	if pb.ID == "" {
		return nil, errors.New("id is required")
	}
	pb.UpdatedAt = time.Now().UTC()
	if err := u.repo.Update(pb); err != nil {
		return nil, ErrNotFound
	}
	return pb, nil
}

func (u *playbookUsecase) Delete(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return u.repo.Delete(id)
}
