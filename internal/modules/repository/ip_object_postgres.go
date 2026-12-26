package repository

import (
	"context"
	"fmt"
	"server/internal/common/entity"
	"server/internal/common/errs"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type IpObjectPostgres struct {
	db *sqlx.DB
}

const (
	ipObjectTable              = "ip_objects"
	ipObjectStatusHistoryTable = "ip_object_status_history"
	ipObjectColumns            = "id, user_id, title, description, jurisdiction, patent_type, status, created_at, updated_at"
)

func NewIpObjectPostgres(db *sqlx.DB) *IpObjectPostgres {
	return &IpObjectPostgres{
		db: db,
	}
}

func (r *IpObjectPostgres) CreateIpObject(ctx context.Context, ipObject *entity.IpObject) error {
	err := withTx(ctx, r.db, func(tx *sqlx.Tx) error {
		query := fmt.Sprintf("INSERT INTO %s (id, user_id, title, description, jurisdiction, patent_type) VALUES ($1, $2, $3, $4, $5, $6) RETURNING %s", ipObjectTable, ipObjectColumns)
		if err := tx.QueryRowxContext(ctx, query, uuid.New(), ipObject.UserId, ipObject.Title, ipObject.Description, ipObject.Jurisdiction, ipObject.PatentType).StructScan(ipObject); err != nil {
			return err
		}

		return insertStatusChange(ctx, tx, &entity.IpObjectStatusChange{
			IpObjectId: ipObject.Id,
			ToStatus:   ipObject.Status,
			ChangedBy:  &ipObject.UserId,
		})
	})

	return mapError(err)
}

func (r *IpObjectPostgres) ListIpObjects(ctx context.Context, filter entity.IpObjectFilter, limit int, offset int) ([]*entity.IpObject, error) {
	where, args := ipObjectFilterClause(filter)
	query := fmt.Sprintf("SELECT %s FROM %s%s ORDER BY created_at DESC, id LIMIT $%d OFFSET $%d", ipObjectColumns, ipObjectTable, where, len(args)+1, len(args)+2)

	ipObjects := make([]*entity.IpObject, 0)
	if err := r.db.SelectContext(ctx, &ipObjects, query, append(args, limit, offset)...); err != nil {
		return nil, mapError(err)
	}
	return ipObjects, nil
}

func (r *IpObjectPostgres) CountIpObjects(ctx context.Context, filter entity.IpObjectFilter) (int, error) {
	where, args := ipObjectFilterClause(filter)
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s%s", ipObjectTable, where)

	var total int
	if err := r.db.GetContext(ctx, &total, query, args...); err != nil {
		return 0, mapError(err)
	}
	return total, nil
}

func (r *IpObjectPostgres) GetIpObjectsById(ctx context.Context, id string) (*entity.IpObject, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE id = $1", ipObjectColumns, ipObjectTable)
	var ipObject entity.IpObject
	if err := r.db.GetContext(ctx, &ipObject, query, id); err != nil {
		return nil, mapError(err)
	}

	return &ipObject, nil
}

func (r *IpObjectPostgres) UpdateIpObject(ctx context.Context, id string, expectedStatus string, update entity.IpObjectUpdate) (*entity.IpObject, error) {
	query := fmt.Sprintf(`UPDATE %s SET
		title = COALESCE($3, title),
		description = COALESCE($4, description),
		jurisdiction = COALESCE($5, jurisdiction),
		patent_type = COALESCE($6::patent_type_enum, patent_type)
		WHERE id = $1 AND status = $2
		RETURNING %s`, ipObjectTable, ipObjectColumns)

	var ipObject entity.IpObject
	err := r.db.QueryRowxContext(ctx, query, id, expectedStatus, update.Title, update.Description, update.Jurisdiction, update.PatentType).StructScan(&ipObject)
	if err != nil {
		return nil, mapError(err)
	}

	return &ipObject, nil
}

func (r *IpObjectPostgres) ChangeIpObjectStatus(ctx context.Context, id string, from string, to string, changedBy string, comment *string) (*entity.IpObject, error) {
	var ipObject entity.IpObject

	err := withTx(ctx, r.db, func(tx *sqlx.Tx) error {
		query := fmt.Sprintf("UPDATE %s SET status = $3 WHERE id = $1 AND status = $2 RETURNING %s", ipObjectTable, ipObjectColumns)
		if err := tx.QueryRowxContext(ctx, query, id, from, to).StructScan(&ipObject); err != nil {
			return err
		}

		return insertStatusChange(ctx, tx, &entity.IpObjectStatusChange{
			IpObjectId: id,
			FromStatus: &from,
			ToStatus:   to,
			ChangedBy:  &changedBy,
			Comment:    comment,
		})
	})
	if err != nil {
		return nil, mapError(err)
	}

	return &ipObject, nil
}

func (r *IpObjectPostgres) GetIpObjectStatusHistory(ctx context.Context, id string) ([]*entity.IpObjectStatusChange, error) {
	query := fmt.Sprintf(`SELECT h.id, h.ip_object_id, h.from_status, h.to_status, h.changed_by, u.username AS changed_by_username, h.comment, h.created_at
		FROM %s h
		LEFT JOIN %s u ON u.id = h.changed_by
		WHERE h.ip_object_id = $1
		ORDER BY h.created_at, h.id`, ipObjectStatusHistoryTable, usersTable)

	history := make([]*entity.IpObjectStatusChange, 0)
	if err := r.db.SelectContext(ctx, &history, query, id); err != nil {
		return nil, mapError(err)
	}
	return history, nil
}

func (r *IpObjectPostgres) DeleteIpObject(ctx context.Context, id string) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE id = $1", ipObjectTable)
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapError(err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errs.ErrNotFound
	}

	return nil
}

func insertStatusChange(ctx context.Context, tx *sqlx.Tx, change *entity.IpObjectStatusChange) error {
	change.Id = uuid.New().String()
	query := fmt.Sprintf("INSERT INTO %s (id, ip_object_id, from_status, to_status, changed_by, comment) VALUES ($1, $2, $3, $4, $5, $6)", ipObjectStatusHistoryTable)
	_, err := tx.ExecContext(ctx, query, change.Id, change.IpObjectId, change.FromStatus, change.ToStatus, change.ChangedBy, change.Comment)
	return err
}

func ipObjectFilterClause(filter entity.IpObjectFilter) (string, []any) {
	conditions := make([]string, 0, 2)
	args := make([]any, 0, 2)

	if filter.UserId != "" {
		args = append(args, filter.UserId)
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", len(args)))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}

	if len(conditions) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}
