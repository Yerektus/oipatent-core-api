package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"server/internal/common/errs"

	"github.com/lib/pq"
)

const (
	pqUniqueViolation           = "23505"
	pqInvalidTextRepresentation = "22P02"
)

func mapError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: %w", errs.ErrNotFound, err)
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case pqUniqueViolation:
			return fmt.Errorf("%w: %w", errs.ErrAlreadyExists, err)
		case pqInvalidTextRepresentation:
			return fmt.Errorf("%w: %w", errs.ErrInvalidInput, err)
		}
	}

	return err
}
