package service

import (
	"github.com/siddlal/PaperScout/models"
	"github.com/siddlal/PaperScout/repository"
)

type PaperService struct {
	repo *repository.PaperRepository
}

func NewPaperRepository(repo *repository.PaperRepository) *PaperService {
	return &PaperService{repo: repo}
}

func (s *PaperService) ListPaper() ([]models.Paper, error) {
	return s.repo.GetAll()
}
