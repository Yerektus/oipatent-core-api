package service

const (
	StatusDraft       = "draft"
	StatusFiled       = "filed"
	StatusExamination = "examination"
	StatusGranted     = "granted"
	StatusRejected    = "rejected"
	StatusWithdrawn   = "withdrawn"
)

type actor int

const (
	actorOwner actor = 1 << iota
	actorReviewer
)

type statusTransition struct {
	from string
	to   string
}

type transitionRule struct {
	actors          actor
	commentRequired bool
}

var statusTransitions = map[statusTransition]transitionRule{
	{StatusDraft, StatusFiled}:           {actors: actorOwner},
	{StatusFiled, StatusExamination}:     {actors: actorReviewer},
	{StatusExamination, StatusGranted}:   {actors: actorReviewer},
	{StatusExamination, StatusRejected}:  {actors: actorReviewer, commentRequired: true},
	{StatusExamination, StatusDraft}:     {actors: actorReviewer, commentRequired: true},
	{StatusDraft, StatusWithdrawn}:       {actors: actorOwner},
	{StatusFiled, StatusWithdrawn}:       {actors: actorOwner},
	{StatusExamination, StatusWithdrawn}: {actors: actorOwner},
}

func (rule transitionRule) allows(requester Requester, ownerId string) bool {
	if requester.Role == RoleAdmin {
		return true
	}
	if rule.actors&actorOwner != 0 && requester.isOwner(ownerId) {
		return true
	}
	if rule.actors&actorReviewer != 0 && requester.Role == RoleModerator && !requester.isOwner(ownerId) {
		return true
	}
	return false
}

func isEditableStatus(status string) bool {
	return status == StatusDraft
}
