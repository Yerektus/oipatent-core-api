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
)

type Requester struct {
	UserId string
	Role   string
}

func (r Requester) canAccessUser(userId string) bool {
	return strings.EqualFold(r.UserId, userId) || r.Role == RoleAdmin || r.Role == RoleModerator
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

func (s *IpObjectService) GetIpObjectsByUserId(ctx context.Context, requester Requester, userId string) ([]*dto.IpObjectDto, error) {
	if !requester.canAccessUser(userId) {
		return nil, errs.ErrForbidden
	}

	ipObjectEntities, err := s.repository.GetIpObjectsByUserId(ctx, userId)
	if err != nil {
		return nil, err
	}

	return mapper.MapIpObjectEntitiesToIpObjectDtos(ipObjectEntities), nil
}

func (s *IpObjectService) GetIpObjectsById(ctx context.Context, requester Requester, id string) (*dto.IpObjectDto, error) {
	ipObjectEntity, err := s.repository.GetIpObjectsById(ctx, id)
	if err != nil {
		return nil, err
	}

	if !requester.canAccessUser(ipObjectEntity.UserId) {
		return nil, errs.ErrForbidden
	}

	return mapper.MapIpObjectEntityToIpObjectDto(ipObjectEntity), nil
}
