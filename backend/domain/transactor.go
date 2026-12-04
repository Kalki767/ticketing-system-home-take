package domain

import "context"

type Transactor interface {
	Run(ctx context.Context, fn func(ctx context.Context) error) error
}
