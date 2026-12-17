package authorisation

import (
	"booking-platform/internal/database"

	"gorm.io/gorm"
)

type Params struct {
	DB *gorm.DB
}
type Module struct {
	Service *Service
	repo    *Repository
}

func New(params Params) *Module {
	repository := NewRepository(params.DB)
	service := NewService(repository, database.NewGormTransactor(params.DB))
	return &Module{
		repo:    repository,
		Service: service,
	}
}
