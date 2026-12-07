package gormrepo

import (
	"time"

	"github.com/xplexer-lab/xplexer/pkg/xkit/entity"
	"gorm.io/gorm"
)

var (
	_ entity.Versioner = new(Model)
)

type Model struct {
	ID        string `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	V         int            `gorm:"column:__v;default:1"`
}

func (m *Model) Version() int {
	return m.V
}

func (m *Model) SetVersion(v int) {
	m.V = v
}

func (m *Model) ToState() (entity.State, error) {
	id, err := entity.ParseId(m.ID)

	if err != nil {
		return entity.State{}, err
	}

	state := entity.State{
		Id:        id,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		Version:   m.V,
	}

	if m.DeletedAt.Valid {
		deletedAt := m.DeletedAt.Time
		state.DeletedAt = &deletedAt
	}

	return state, nil
}

func (m *Model) LoadState(s entity.State) error {
	m.ID = s.Id.Hex()
	m.CreatedAt = s.CreatedAt
	m.UpdatedAt = s.UpdatedAt

	m.DeletedAt = gorm.DeletedAt{}
	if s.DeletedAt != nil {
		m.DeletedAt = gorm.DeletedAt{Time: *s.DeletedAt, Valid: true}
	}

	m.V = s.Version
	return nil
}
