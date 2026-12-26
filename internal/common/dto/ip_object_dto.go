package dto

import "time"

type CreateIpObjectDto struct {
	Title        string `json:"title" validate:"required,min=3,max=50"`
	Description  string `json:"description" validate:"required,min=10,max=1024"`
	Jurisdiction string `json:"jurisdiction" validate:"required,min=1,max=10"`
	PatentType   string `json:"patent_type" validate:"required,oneof=invention utility_model industrial_design"`
}

type UpdateIpObjectDto struct {
	Title        *string `json:"title" validate:"omitempty,min=3,max=50"`
	Description  *string `json:"description" validate:"omitempty,min=10,max=1024"`
	Jurisdiction *string `json:"jurisdiction" validate:"omitempty,min=1,max=10"`
	PatentType   *string `json:"patent_type" validate:"omitempty,oneof=invention utility_model industrial_design"`
}

func (d UpdateIpObjectDto) IsEmpty() bool {
	return d.Title == nil && d.Description == nil && d.Jurisdiction == nil && d.PatentType == nil
}

type IpObjectDto struct {
	Id           string    `json:"id"`
	UserId       string    `json:"user_id"`
	Title        string    `json:"title"`
	PatentType   string    `json:"patent_type"`
	Description  string    `json:"description"`
	Jurisdiction string    `json:"jurisdiction"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type IpObjectListQuery struct {
	Limit  int    `form:"limit" validate:"omitempty,min=1,max=100"`
	Offset int    `form:"offset" validate:"omitempty,min=0"`
	Status string `form:"status" validate:"omitempty,oneof=draft filed examination granted rejected withdrawn"`
}

type PaginationDto struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Total  int `json:"total"`
}

type IpObjectsPageDto struct {
	IpObjects  []*IpObjectDto `json:"ip_objects"`
	Pagination PaginationDto  `json:"pagination"`
}

type ChangeIpObjectStatusDto struct {
	Status  string `json:"status" validate:"required,oneof=draft filed examination granted rejected withdrawn"`
	Comment string `json:"comment" validate:"max=1000"`
}

type UserRefDto struct {
	Id       string `json:"id"`
	Username string `json:"username"`
}

type IpObjectStatusChangeDto struct {
	Id         string      `json:"id"`
	FromStatus *string     `json:"from_status"`
	ToStatus   string      `json:"to_status"`
	ChangedBy  *UserRefDto `json:"changed_by"`
	Comment    *string     `json:"comment"`
	CreatedAt  time.Time   `json:"created_at"`
}
