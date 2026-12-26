package mapper

import (
	"server/internal/common/dto"
	"server/internal/common/entity"
)

func MapIpObjectEntitiesToIpObjectDtos(entities []*entity.IpObject) []*dto.IpObjectDto {
	dtos := make([]*dto.IpObjectDto, 0)

	for _, e := range entities {
		dtos = append(dtos, MapIpObjectEntityToIpObjectDto(e))
	}

	return dtos
}

func MapIpObjectEntityToIpObjectDto(entity *entity.IpObject) *dto.IpObjectDto {
	return &dto.IpObjectDto{
		Id:           entity.Id,
		UserId:       entity.UserId,
		Title:        entity.Title,
		Description:  entity.Description,
		Jurisdiction: entity.Jurisdiction,
		PatentType:   entity.PatentType,
		Status:       entity.Status,
		CreatedAt:    entity.CreatedAt,
		UpdatedAt:    entity.UpdatedAt,
	}
}

func MapIpObjectStatusChangesToDtos(entities []*entity.IpObjectStatusChange) []*dto.IpObjectStatusChangeDto {
	dtos := make([]*dto.IpObjectStatusChangeDto, 0, len(entities))

	for _, e := range entities {
		change := &dto.IpObjectStatusChangeDto{
			Id:         e.Id,
			FromStatus: e.FromStatus,
			ToStatus:   e.ToStatus,
			Comment:    e.Comment,
			CreatedAt:  e.CreatedAt,
		}
		if e.ChangedBy != nil {
			change.ChangedBy = &dto.UserRefDto{Id: *e.ChangedBy}
			if e.ChangedByUsername != nil {
				change.ChangedBy.Username = *e.ChangedByUsername
			}
		}
		dtos = append(dtos, change)
	}

	return dtos
}
