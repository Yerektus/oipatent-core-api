package entity

import "time"

type IpObject struct {
	Id           string    `db:"id"`
	UserId       string    `db:"user_id"`
	Title        string    `db:"title"`
	PatentType   string    `db:"patent_type"`
	Description  string    `db:"description"`
	Jurisdiction string    `db:"jurisdiction"`
	Status       string    `db:"status"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

type IpObjectUpdate struct {
	Title        *string
	Description  *string
	Jurisdiction *string
	PatentType   *string
}

type IpObjectFilter struct {
	UserId string
	Status string
}

type IpObjectStatusChange struct {
	Id                string    `db:"id"`
	IpObjectId        string    `db:"ip_object_id"`
	FromStatus        *string   `db:"from_status"`
	ToStatus          string    `db:"to_status"`
	ChangedBy         *string   `db:"changed_by"`
	ChangedByUsername *string   `db:"changed_by_username"`
	Comment           *string   `db:"comment"`
	CreatedAt         time.Time `db:"created_at"`
}
