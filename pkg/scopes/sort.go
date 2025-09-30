package scopes

import (
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalidSortDirection = errors.New("invalid sort direction")
)

type SortDirection = string

const (
	AscSortDirection  SortDirection = "asc"
	DescSortDirection SortDirection = "desc"
)

type SortableField struct {
	Column    string
	Direction SortDirection
}

func NewSortableField(column, direction string) (*SortableField, error) {
	if direction != AscSortDirection && direction != DescSortDirection {
		return nil, ErrInvalidSortDirection
	}
	return &SortableField{
		Column:    column,
		Direction: direction,
	}, nil
}

func Sort(sorts ...SortableField) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		for _, field := range sorts {
			db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: field.Column}, Desc: field.Direction == DescSortDirection})
		}
		return db
	}
}
