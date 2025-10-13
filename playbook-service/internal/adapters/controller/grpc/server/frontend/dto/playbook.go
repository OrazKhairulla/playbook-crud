package dto

import (
	svc "github.com/OrazKhairulla/playbook-crud/apis/gen/playbook-service/frontend/v1"
	"github.com/OrazKhairulla/playbook-crud/internal/model"
)

func toPlaybookfromCreatePlaybookRequest(req *svc.CreatePlaybookRequest) *model.Playbook {
	return &model.Playbook{
		ID:          req.Id,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Version:     req.Version,
		Deleted:     req.Deleted,
	}
}

func fromPlaybookToPlaybookResponse(pb *model.Playbook) *svc.PlaybookResponse {
	return &svc.PlaybookResponse{
		Id:          pb.ID,
		Name:        pb.Name,
		Description: pb.Description,
		Category:    pb.Category,
		Version:     pb.Version,
		Deleted:     pb.Deleted,
	}
}
