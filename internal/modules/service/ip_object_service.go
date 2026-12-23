package service

import (
	"server/internal/common/dto"
	"server/internal/common/entity"
	"server/internal/common/errs"
	"server/internal/common/mapper"
	"server/internal/config"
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
	cfg        *config.Config
}

func NewIpOjbectService(repository *repository.Repository, cfg *config.Config) *IpObjectService {
	return &IpObjectService{
		repository: repository,
		cfg:        cfg,
	}
}

func (s *IpObjectService) CreateIpObject(userId string, ipObject dto.CreateIpObjectDto) (*dto.IpObjectDto, error) {
	ipObjectEntity := &entity.IpObject{
		UserId:       userId,
		Title:        ipObject.Title,
		Description:  ipObject.Description,
		Jurisdiction: ipObject.Jurisdiction,
		PatentType:   ipObject.PatentType,
	}

	if err := s.repository.CreateIpObject(ipObjectEntity); err != nil {
		return nil, err
	}

	return mapper.MapIpObjectEntityToIpObjectDto(ipObjectEntity), nil
}

func (s *IpObjectService) GetIpObjectsByUserId(requester Requester, userId string) ([]*dto.IpObjectDto, error) {
	if !requester.canAccessUser(userId) {
		return nil, errs.ErrForbidden
	}

	ipObjectEntities, err := s.repository.GetIpObjectsByUserId(userId)
	if err != nil {
		return nil, err
	}

	return mapper.MapIpObjectEntitiesToIpObjectDtos(ipObjectEntities), nil
}

func (s *IpObjectService) GetIpObjectsById(requester Requester, id string) (*dto.IpObjectDto, error) {
	ipObjectEntity, err := s.repository.GetIpObjectsById(id)
	if err != nil {
		return nil, err
	}

	if !requester.canAccessUser(ipObjectEntity.UserId) {
		return nil, errs.ErrForbidden
	}

	return mapper.MapIpObjectEntityToIpObjectDto(ipObjectEntity), nil
}
