package service

import (
	"context"
	"errors"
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

func (r Requester) isReviewer() bool {
	return r.Role == RoleAdmin || r.Role == RoleModerator
}

func (r Requester) canReadUser(userId string) bool {
	return r.isOwner(userId) || r.isReviewer()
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

func (s *IpObjectService) ListIpObjects(ctx context.Context, requester Requester, query dto.IpObjectListQuery) (*dto.IpObjectsPageDto, error) {
	if !requester.isReviewer() {
		return nil, errs.ErrForbidden
	}

	return s.listPage(ctx, entity.IpObjectFilter{Status: query.Status}, query)
}

func (s *IpObjectService) GetIpObjectsByUserId(ctx context.Context, requester Requester, userId string, query dto.IpObjectListQuery) (*dto.IpObjectsPageDto, error) {
	if !requester.canReadUser(userId) {
		return nil, errs.ErrForbidden
	}

	return s.listPage(ctx, entity.IpObjectFilter{UserId: userId, Status: query.Status}, query)
}

func (s *IpObjectService) listPage(ctx context.Context, filter entity.IpObjectFilter, query dto.IpObjectListQuery) (*dto.IpObjectsPageDto, error) {
	limit := query.Limit
	if limit <= 0 {
		limit = DefaultPageLimit
	}
	offset := max(query.Offset, 0)

	ipObjectEntities, err := s.repository.ListIpObjects(ctx, filter, limit, offset)
	if err != nil {
		return nil, err
	}

	total, err := s.repository.CountIpObjects(ctx, filter)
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
	ipObjectEntity, err := s.getReadable(ctx, requester, id)
	if err != nil {
		return nil, err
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
	if !isEditableStatus(existing.Status) {
		return nil, errs.ErrNotEditable
	}

	updated, err := s.repository.UpdateIpObject(ctx, id, existing.Status, entity.IpObjectUpdate{
		Title:        input.Title,
		Description:  input.Description,
		Jurisdiction: input.Jurisdiction,
		PatentType:   input.PatentType,
	})
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.ErrNotEditable
		}
		return nil, err
	}

	return mapper.MapIpObjectEntityToIpObjectDto(updated), nil
}

func (s *IpObjectService) ChangeIpObjectStatus(ctx context.Context, requester Requester, id string, input dto.ChangeIpObjectStatusDto) (*dto.IpObjectDto, error) {
	existing, err := s.getReadable(ctx, requester, id)
	if err != nil {
		return nil, err
	}

	rule, ok := statusTransitions[statusTransition{from: existing.Status, to: input.Status}]
	if !ok {
		return nil, errs.ErrInvalidStatusTransition
	}
	if !rule.allows(requester, existing.UserId) {
		return nil, errs.ErrForbidden
	}

	comment := strings.TrimSpace(input.Comment)
	if rule.commentRequired && comment == "" {
		return nil, errs.ErrCommentRequired
	}

	var commentPtr *string
	if comment != "" {
		commentPtr = &comment
	}

	updated, err := s.repository.ChangeIpObjectStatus(ctx, id, existing.Status, input.Status, requester.UserId, commentPtr)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.ErrInvalidStatusTransition
		}
		return nil, err
	}

	return mapper.MapIpObjectEntityToIpObjectDto(updated), nil
}

func (s *IpObjectService) GetIpObjectStatusHistory(ctx context.Context, requester Requester, id string) ([]*dto.IpObjectStatusChangeDto, error) {
	if _, err := s.getReadable(ctx, requester, id); err != nil {
		return nil, err
	}

	history, err := s.repository.GetIpObjectStatusHistory(ctx, id)
	if err != nil {
		return nil, err
	}

	return mapper.MapIpObjectStatusChangesToDtos(history), nil
}

func (s *IpObjectService) DeleteIpObject(ctx context.Context, requester Requester, id string) error {
	existing, err := s.repository.GetIpObjectsById(ctx, id)
	if err != nil {
		return err
	}

	if !requester.canModifyUser(existing.UserId) {
		return errs.ErrForbidden
	}
	if requester.Role != RoleAdmin && !isEditableStatus(existing.Status) {
		return errs.ErrNotEditable
	}

	return s.repository.DeleteIpObject(ctx, id)
}

func (s *IpObjectService) getReadable(ctx context.Context, requester Requester, id string) (*entity.IpObject, error) {
	ipObjectEntity, err := s.repository.GetIpObjectsById(ctx, id)
	if err != nil {
		return nil, err
	}

	if !requester.canReadUser(ipObjectEntity.UserId) {
		return nil, errs.ErrForbidden
	}

	return ipObjectEntity, nil
}
