package handler

import (
	"github.com/OrazKhairulla/playbook-crud/api-gateway/internal/model"
	"github.com/gin-gonic/gin"
)

type PlaybookHandler struct {
	List []model.Playbook
}

func NewPlaybook() *PlaybookHandler {
	mockData := []model.Playbook{
		{
			ID:          "playbook-001",
			Name:        "Incident Response - Security Breach",
			Description: "Standard operating procedure for handling security breaches and data leaks",
			Category:    "Security",
			Version:     "2.1.0",
			Status:      "active",
			Tags:        []string{"security", "incident-response", "breach", "sop"},
			CreatedAt:   "2024-01-10T09:00:00Z",
			UpdatedAt:   "2024-03-15T14:30:00Z",
		},
		{
			ID:          "playbook-002",
			Name:        "Server Deployment Process",
			Description: "Step-by-step guide for deploying new servers in production environment",
			Category:    "Operations",
			Version:     "1.3.0",
			Status:      "active",
			Tags:        []string{"deployment", "servers", "operations", "automation"},
			CreatedAt:   "2024-02-01T11:15:00Z",
			UpdatedAt:   "2024-03-20T10:45:00Z",
		},
		{
			ID:          "playbook-003",
			Name:        "Database Migration Procedure",
			Description: "Comprehensive guide for migrating databases between environments",
			Category:    "Database",
			Version:     "1.0.0",
			Status:      "draft",
			Tags:        []string{"database", "migration", "postgresql", "backup"},
			CreatedAt:   "2024-03-05T13:20:00Z",
			UpdatedAt:   "2024-03-28T16:10:00Z",
		},
		{
			ID:          "playbook-004",
			Name:        "Customer Onboarding Workflow",
			Description: "Complete customer onboarding process from signup to first use",
			Category:    "Customer Success",
			Version:     "3.2.0",
			Status:      "active",
			Tags:        []string{"onboarding", "customer-success", "workflow", "automation"},
			CreatedAt:   "2023-12-15T08:30:00Z",
			UpdatedAt:   "2024-03-25T09:15:00Z",
		},
		{
			ID:          "playbook-005",
			Name:        "Emergency Rollback Process",
			Description: "Emergency procedures for rolling back deployments in case of critical issues",
			Category:    "Operations",
			Version:     "1.5.0",
			Status:      "active",
			Tags:        []string{"rollback", "emergency", "deployment", "recovery"},
			CreatedAt:   "2024-01-20T14:00:00Z",
			UpdatedAt:   "2024-02-18T11:30:00Z",
		},
		{
			ID:          "playbook-006",
			Name:        "Code Review Standards",
			Description: "Guidelines and best practices for conducting code reviews",
			Category:    "Development",
			Version:     "2.0.0",
			Status:      "archived",
			Tags:        []string{"code-review", "development", "standards", "best-practices"},
			CreatedAt:   "2023-11-08T10:45:00Z",
			UpdatedAt:   "2024-01-30T15:20:00Z",
		},
	}

	return &PlaybookHandler{
		List: mockData,
	}
}

func (p *PlaybookHandler) Create(ctx *gin.Context) {
	var req model.Playbook
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(400, map[string]string{"error": "Invalid request"})
		return
	}

	p.List = append(p.List, req)
	ctx.JSON(201, req)
}

func (p *PlaybookHandler) GetAll(ctx *gin.Context) {
	ctx.JSON(200, p.List)
}
