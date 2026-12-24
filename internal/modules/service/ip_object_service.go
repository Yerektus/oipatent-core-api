package service

import (
	"context"
	"server/internal/common/dto"
	"server/internal/common/entity"
	"server/internal/common/errs"
	"server/internal/common/mapper"
	"server/internal/modules/repository"
	"strings"
)

const (
	RoleAdmin     = "admin"
	RoleModerator = "moderator"

	DefaultPageLimit = 20
)

type Requester struct {
	UserId string
	Role   string
}

func (r Requester) isOwner(userId string) bool {
	return strings.EqualFold(r.UserId, userId)
}

func (r Requester) canReadUser(userId string) bool {
	return r.isOwner(userId) || r.Role == RoleAdmin || r.Role == RoleModerator
}

func (r Requester) canModifyUser(userId string) bool {
	return r.isOwner(userId) || r.Role == RoleAdmin
}

type IpObjectService struct {
	repository *repository.Repository
}

func NewIpObjectService(repository *repository.Repository) *IpObjectService {
	return &IpObjectService{
		repository: repository,
	}
}

func (s *IpObjectService) CreateIpObject(ctx context.Context, userId string, ipObject dto.CreateIpObjectDto) (*dto.IpObjectDto, error) {
	ipObjectEntity := &entity.IpObject{
		UserId:       userId,
		Title:        ipObject.Title,
		Description:  ipObject.Description,
		Jurisdiction: ipObject.Jurisdiction,
		PatentType:   ipObject.PatentType,
	}

	if err := s.repository.CreateIpObject(ctx, ipObjectEntity); err != nil {
		return nil, err
	}

	return mapper.MapIpObjectEntityToIpObjectDto(ipObjectEntity), nil
}

func (s *IpObjectService) GetIpObjectsByUserId(ctx context.Context, requester Requester, userId string, page dto.PaginationQuery) (*dto.IpObjectsPageDto, error) {
	if !requester.canReadUser(userId) {
		return nil, errs.ErrForbidden
	}

	limit := page.Limit
	if limit <= 0 {
		limit = DefaultPageLimit
	}
	offset := max(page.Offset, 0)

	ipObjectEntities, err := s.repository.GetIpObjectsByUserId(ctx, userId, limit, offset)
	if err != nil {
		return nil, err
	}

	total, err := s.repository.CountIpObjectsByUserId(ctx, userId)
	if err != nil {
		return nil, err
	}

	return &dto.IpObjectsPageDto{
		IpObjects: mapper.MapIpObjectEntitiesToIpObjectDtos(ipObjectEntities),
		Pagination: dto.PaginationDto{
			Limit:  limit,
			Offset: offset,
			Total:  total,
		},
	}, nil
}

func (s *IpObjectService) GetIpObjectsById(ctx context.Context, requester Requester, id string) (*dto.IpObjectDto, error) {
	ipObjectEntity, err := s.repository.GetIpObjectsById(ctx, id)
	if err != nil {
		return nil, err
	}

	if !requester.canReadUser(ipObjectEntity.UserId) {
		return nil, errs.ErrForbidden
	}

	return mapper.MapIpObjectEntityToIpObjectDto(ipObjectEntity), nil
}

func (s *IpObjectService) UpdateIpObject(ctx context.Context, requester Requester, id string, input dto.UpdateIpObjectDto) (*dto.IpObjectDto, error) {
	if input.IsEmpty() {
		return nil, errs.ErrInvalidInput
	}

	existing, err := s.repository.GetIpObjectsById(ctx, id)
	if err != nil {
		return nil, err
	}

	if !requester.canModifyUser(existing.UserId) {
		return nil, errs.ErrForbidden
	}

	updated, err := s.repository.UpdateIpObject(ctx, id, entity.IpObjectUpdate{
		Title:        input.Title,
		Description:  input.Description,
		Jurisdiction: input.Jurisdiction,
		PatentType:   input.PatentType,
	})
	if err != nil {
		return nil, err
	}

	return mapper.MapIpObjectEntityToIpObjectDto(updated), nil
}

func (s *IpObjectService) DeleteIpObject(ctx context.Context, requester Requester, id string) error {
	existing, err := s.repository.GetIpObjectsById(ctx, id)
	if err != nil {
		return err
	}

	if !requester.canModifyUser(existing.UserId) {
		return errs.ErrForbidden
	}

	return s.repository.DeleteIpObject(ctx, id)
}
