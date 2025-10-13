// TODO: change the InMemoryPlaybookRepo to Postgres implementation

package inmemory

import (
	"errors"
	"sync"
	"time"

	"github.com/OrazKhairulla/playbook-crud/internal/model"
	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("playbook not found")
)

type InMemoryPlaybookRepo struct {
	mu      sync.RWMutex
	records map[string]*model.Playbook
}
?
func NewInMemoryPlaybookRepo() *InMemoryPlaybookRepo {
	return &InMemoryPlaybookRepo{
		records: make(map[string]*model.Playbook),
	}
}

func (r *InMemoryPlaybookRepo) Create(pb *model.Playbook) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if pb.ID == "" {
		pb.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	pb.CreatedAt = now
	pb.UpdatedAt = now
	r.records[pb.ID] = pb
	return nil
}

func (r *InMemoryPlaybookRepo) GetAll() ([]*model.Playbook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*model.Playbook, 0, len(r.records))
	for _, v := range r.records {
		if !v.Deleted {
			out = append(out, v)
		}
	}
	return out, nil
}

func (r *InMemoryPlaybookRepo) GetByID(id string) (*model.Playbook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.records[id]
	if !ok || v.Deleted {
		return nil, ErrNotFound
	}
	return v, nil
}

func (r *InMemoryPlaybookRepo) Update(pb *model.Playbook) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.records[pb.ID]
	if !ok || cur.Deleted {
		return ErrNotFound
	}
	pb.CreatedAt = cur.CreatedAt
	pb.UpdatedAt = time.Now().UTC()
	r.records[pb.ID] = pb
	return nil
}

func (r *InMemoryPlaybookRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.records[id]
	if !ok || cur.Deleted {
		return ErrNotFound
	}
	cur.Deleted = true
	cur.UpdatedAt = time.Now().UTC()
	return nil
}
