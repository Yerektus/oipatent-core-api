package repository

import (
	"context"
	"fmt"
	"server/internal/common/entity"
	"server/internal/common/errs"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type IpObjectPostgres struct {
	db *sqlx.DB
}

const (
	ipObjectTable   = "ip_objects"
	ipObjectColumns = "id, user_id, title, description, jurisdiction, patent_type, created_at, updated_at"
)

func NewIpObjectPostgres(db *sqlx.DB) *IpObjectPostgres {
	return &IpObjectPostgres{
		db: db,
	}
}

func (r *IpObjectPostgres) CreateIpObject(ctx context.Context, ipObject *entity.IpObject) error {
	query := fmt.Sprintf("INSERT INTO %s (id, user_id, title, description, jurisdiction, patent_type) VALUES ($1, $2, $3, $4, $5, $6) RETURNING %s", ipObjectTable, ipObjectColumns)
	id := uuid.New()
	err := r.db.QueryRowxContext(ctx, query, id, ipObject.UserId, ipObject.Title, ipObject.Description, ipObject.Jurisdiction, ipObject.PatentType).StructScan(ipObject)
	return mapError(err)
}

func (r *IpObjectPostgres) GetIpObjectsByUserId(ctx context.Context, userId string, limit int, offset int) ([]*entity.IpObject, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE user_id = $1 ORDER BY created_at DESC, id LIMIT $2 OFFSET $3", ipObjectColumns, ipObjectTable)
	ipObjects := make([]*entity.IpObject, 0)
	if err := r.db.SelectContext(ctx, &ipObjects, query, userId, limit, offset); err != nil {
		return nil, mapError(err)
	}
	return ipObjects, nil
}

func (r *IpObjectPostgres) CountIpObjectsByUserId(ctx context.Context, userId string) (int, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE user_id = $1", ipObjectTable)
	var total int
	if err := r.db.GetContext(ctx, &total, query, userId); err != nil {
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

func (r *IpObjectPostgres) UpdateIpObject(ctx context.Context, id string, update entity.IpObjectUpdate) (*entity.IpObject, error) {
	query := fmt.Sprintf(`UPDATE %s SET
		title = COALESCE($2, title),
		description = COALESCE($3, description),
		jurisdiction = COALESCE($4, jurisdiction),
		patent_type = COALESCE($5::patent_type_enum, patent_type)
		WHERE id = $1
		RETURNING %s`, ipObjectTable, ipObjectColumns)

	var ipObject entity.IpObject
	err := r.db.QueryRowxContext(ctx, query, id, update.Title, update.Description, update.Jurisdiction, update.PatentType).StructScan(&ipObject)
	if err != nil {
		return nil, mapError(err)
	}

	return &ipObject, nil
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
