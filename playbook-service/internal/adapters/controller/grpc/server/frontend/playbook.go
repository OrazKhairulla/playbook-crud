package frontend

import (
	svc "github.com/OrazKhairulla/playbook-crud\apis\gen\playbook-service\frontend\v1"
)
type Playbook struct {
	svc.UnimplementedPlaybookServiceServer
	uc PlaybookUsecase
	

}

func NewPlaybook(uc PlaybookUsecase) *Playbook {
	return &Playbook{uc: uc}

}

func (p *Playbook) Create(ctx context.Context, req *svc.CreatePlaybookRequest) (*svc.PlaybookResponse, error) {
	pb := toPlaybookfromCreatePlaybookRequest(req)
	created, err := p.uc.Create(pb)
	if err != nil {
		return nil, err
	}
	return fromPlaybookToPlaybookResponse(created), nil
}	