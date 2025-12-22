package repository

import (
	"database/sql"

	"github.com/siddlal/PaperScout/models"
)

type PaperRepository struct {
	db *sql.DB
}

func NewPaperRepository(db *sql.DB) *PaperRepository {
	return &PaperRepository{db: db}
} // understand this func and what{db: db} mean and the the func part !

func (r *PaperRepository) GetAll() ([]models.Paper, error) {
	rows, err := r.db.Query(`
		Select id, title, authors, summary, source, url, published_at
		From Paper
		Order By published_at DESC
		LIMIT 20 `)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var papers []models.Paper

	for rows.Next() {
		var p models.Paper
		rows.Scan(&p.ID, &p.Title, &p.Authors, &p.Summary, &p.Source, &p.URL, &p.PublishedAt)

		papers = append(papers, p)
	}

	return papers, nil

}
