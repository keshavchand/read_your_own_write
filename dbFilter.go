package main

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type DBFilter interface {
	Filter(ctx context.Context, LSN uint64, conn []*pgx.Conn) ([]*pgx.Conn, error)
}

func NewEagerDbFilter() DBFilter {
	return &eagerDbFilter{}
}

type eagerDbFilter struct{}

func (filter *eagerDbFilter) Filter(ctx context.Context, LSN uint64, conn []*pgx.Conn) ([]*pgx.Conn, error) {
	result := []*pgx.Conn{}
	for _, db := range conn {
		last, err := getLastLsnFollower(ctx, db)
		if err != nil {
			return result, err
		}
		if last >= LSN {
			result = append(result, db)
		}
	}
	return result, nil
}
