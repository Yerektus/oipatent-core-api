package service_test

import (
	"context"
	"errors"
	"server/internal/common/dto"
	"server/internal/common/entity"
	"server/internal/common/errs"
	"server/internal/modules/repository"
	"server/internal/modules/repository/mocks"
	"server/internal/modules/service"
	"testing"

	"go.uber.org/mock/gomock"
)

const (
	ownerId = "11111111-1111-1111-1111-111111111111"
	otherId = "22222222-2222-2222-2222-222222222222"
	objId   = "33333333-3333-3333-3333-333333333333"
)

var (
	owner          = service.Requester{UserId: ownerId, Role: "user"}
	stranger       = service.Requester{UserId: otherId, Role: "user"}
	moderator      = service.Requester{UserId: otherId, Role: service.RoleModerator}
	ownerModerator = service.Requester{UserId: ownerId, Role: service.RoleModerator}
	admin          = service.Requester{UserId: otherId, Role: service.RoleAdmin}
)

func newIpObjectService(t *testing.T) (*service.IpObjectService, *mocks.MockIpObject) {
	ctrl := gomock.NewController(t)
	objects := mocks.NewMockIpObject(ctrl)
	return service.NewIpObjectService(&repository.Repository{IpObject: objects}), objects
}

func objectInStatus(status string) *entity.IpObject {
	return &entity.IpObject{Id: objId, UserId: ownerId, Title: "Engine", Status: status}
}

func strPtr(s string) *string {
	return &s
}

func TestListIpObjectsOnlyForReviewers(t *testing.T) {
	svc, _ := newIpObjectService(t)

	for _, requester := range []service.Requester{owner, stranger} {
		if _, err := svc.ListIpObjects(context.Background(), requester, dto.IpObjectListQuery{}); !errors.Is(err, errs.ErrForbidden) {
			t.Fatalf("role %s: expected ErrForbidden, got %v", requester.Role, err)
		}
	}
}

func TestListIpObjectsFiltersByStatus(t *testing.T) {
	svc, objects := newIpObjectService(t)
	filter := entity.IpObjectFilter{Status: service.StatusFiled}

	objects.EXPECT().ListIpObjects(gomock.Any(), filter, service.DefaultPageLimit, 0).Return([]*entity.IpObject{objectInStatus(service.StatusFiled)}, nil)
	objects.EXPECT().CountIpObjects(gomock.Any(), filter).Return(1, nil)

	page, err := svc.ListIpObjects(context.Background(), moderator, dto.IpObjectListQuery{Status: service.StatusFiled})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.IpObjects) != 1 || page.IpObjects[0].Status != service.StatusFiled {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestGetIpObjectsByUserIdForbiddenForOtherUser(t *testing.T) {
	svc, _ := newIpObjectService(t)

	_, err := svc.GetIpObjectsByUserId(context.Background(), stranger, ownerId, dto.IpObjectListQuery{})
	if !errors.Is(err, errs.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestGetIpObjectsByUserIdUsesDefaultPage(t *testing.T) {
	svc, objects := newIpObjectService(t)
	filter := entity.IpObjectFilter{UserId: ownerId}

	objects.EXPECT().ListIpObjects(gomock.Any(), filter, service.DefaultPageLimit, 0).Return([]*entity.IpObject{objectInStatus(service.StatusDraft)}, nil)
	objects.EXPECT().CountIpObjects(gomock.Any(), filter).Return(42, nil)

	page, err := svc.GetIpObjectsByUserId(context.Background(), owner, ownerId, dto.IpObjectListQuery{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.IpObjects) != 1 || page.Pagination != (dto.PaginationDto{Limit: service.DefaultPageLimit, Offset: 0, Total: 42}) {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestGetIpObjectsByUserIdPassesPageAndStatus(t *testing.T) {
	svc, objects := newIpObjectService(t)
	filter := entity.IpObjectFilter{UserId: ownerId, Status: service.StatusGranted}

	objects.EXPECT().ListIpObjects(gomock.Any(), filter, 5, 10).Return([]*entity.IpObject{}, nil)
	objects.EXPECT().CountIpObjects(gomock.Any(), filter).Return(0, nil)

	query := dto.IpObjectListQuery{Limit: 5, Offset: 10, Status: service.StatusGranted}
	if _, err := svc.GetIpObjectsByUserId(context.Background(), moderator, ownerId, query); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetIpObjectsById(t *testing.T) {
	tests := []struct {
		name      string
		requester service.Requester
		wantErr   error
	}{
		{name: "owner", requester: owner},
		{name: "admin", requester: admin},
		{name: "moderator", requester: moderator},
		{name: "stranger", requester: stranger, wantErr: errs.ErrForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, objects := newIpObjectService(t)
			objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(service.StatusDraft), nil)

			_, err := svc.GetIpObjectsById(context.Background(), tt.requester, objId)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestUpdateIpObjectRejectsEmptyInput(t *testing.T) {
	svc, _ := newIpObjectService(t)

	_, err := svc.UpdateIpObject(context.Background(), owner, objId, dto.UpdateIpObjectDto{})
	if !errors.Is(err, errs.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestUpdateIpObjectForbiddenForModerator(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(service.StatusDraft), nil)

	_, err := svc.UpdateIpObject(context.Background(), moderator, objId, dto.UpdateIpObjectDto{Title: strPtr("New title")})
	if !errors.Is(err, errs.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestUpdateIpObjectOnlyInDraft(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(service.StatusFiled), nil)

	_, err := svc.UpdateIpObject(context.Background(), owner, objId, dto.UpdateIpObjectDto{Title: strPtr("New title")})
	if !errors.Is(err, errs.ErrNotEditable) {
		t.Fatalf("expected ErrNotEditable, got %v", err)
	}
}

func TestUpdateIpObjectByOwner(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(service.StatusDraft), nil)
	objects.EXPECT().UpdateIpObject(gomock.Any(), objId, service.StatusDraft, entity.IpObjectUpdate{Title: strPtr("New title")}).
		Return(&entity.IpObject{Id: objId, UserId: ownerId, Title: "New title", Status: service.StatusDraft}, nil)

	updated, err := svc.UpdateIpObject(context.Background(), owner, objId, dto.UpdateIpObjectDto{Title: strPtr("New title")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Title != "New title" {
		t.Fatalf("unexpected title: %s", updated.Title)
	}
}

func TestUpdateIpObjectStatusChangedConcurrently(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(service.StatusDraft), nil)
	objects.EXPECT().UpdateIpObject(gomock.Any(), objId, service.StatusDraft, gomock.Any()).Return(nil, errs.ErrNotFound)

	_, err := svc.UpdateIpObject(context.Background(), owner, objId, dto.UpdateIpObjectDto{Title: strPtr("New title")})
	if !errors.Is(err, errs.ErrNotEditable) {
		t.Fatalf("expected ErrNotEditable, got %v", err)
	}
}

func TestChangeIpObjectStatusRules(t *testing.T) {
	tests := []struct {
		name      string
		requester service.Requester
		from      string
		to        string
		comment   string
		wantErr   error
	}{
		{name: "owner files draft", requester: owner, from: service.StatusDraft, to: service.StatusFiled},
		{name: "moderator cannot file someone else's draft", requester: moderator, from: service.StatusDraft, to: service.StatusFiled, wantErr: errs.ErrForbidden},
		{name: "admin files draft", requester: admin, from: service.StatusDraft, to: service.StatusFiled},
		{name: "moderator starts examination", requester: moderator, from: service.StatusFiled, to: service.StatusExamination},
		{name: "owner cannot start examination", requester: owner, from: service.StatusFiled, to: service.StatusExamination, wantErr: errs.ErrForbidden},
		{name: "moderator cannot review own object", requester: ownerModerator, from: service.StatusFiled, to: service.StatusExamination, wantErr: errs.ErrForbidden},
		{name: "moderator grants", requester: moderator, from: service.StatusExamination, to: service.StatusGranted},
		{name: "owner cannot grant", requester: owner, from: service.StatusExamination, to: service.StatusGranted, wantErr: errs.ErrForbidden},
		{name: "reject needs comment", requester: moderator, from: service.StatusExamination, to: service.StatusRejected, comment: "   ", wantErr: errs.ErrCommentRequired},
		{name: "reject with comment", requester: moderator, from: service.StatusExamination, to: service.StatusRejected, comment: "No novelty"},
		{name: "return to draft needs comment", requester: moderator, from: service.StatusExamination, to: service.StatusDraft, wantErr: errs.ErrCommentRequired},
		{name: "return to draft with comment", requester: moderator, from: service.StatusExamination, to: service.StatusDraft, comment: "Fix claims"},
		{name: "owner withdraws filed", requester: owner, from: service.StatusFiled, to: service.StatusWithdrawn},
		{name: "moderator cannot withdraw", requester: moderator, from: service.StatusFiled, to: service.StatusWithdrawn, wantErr: errs.ErrForbidden},
		{name: "draft cannot jump to granted", requester: admin, from: service.StatusDraft, to: service.StatusGranted, wantErr: errs.ErrInvalidStatusTransition},
		{name: "granted is final", requester: admin, from: service.StatusGranted, to: service.StatusDraft, wantErr: errs.ErrInvalidStatusTransition},
		{name: "withdrawn is final", requester: owner, from: service.StatusWithdrawn, to: service.StatusDraft, wantErr: errs.ErrInvalidStatusTransition},
		{name: "same status", requester: owner, from: service.StatusDraft, to: service.StatusDraft, wantErr: errs.ErrInvalidStatusTransition},
		{name: "stranger cannot see object", requester: stranger, from: service.StatusDraft, to: service.StatusFiled, wantErr: errs.ErrForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, objects := newIpObjectService(t)
			objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(tt.from), nil)
			if tt.wantErr == nil {
				objects.EXPECT().ChangeIpObjectStatus(gomock.Any(), objId, tt.from, tt.to, tt.requester.UserId, gomock.Any()).
					Return(objectInStatus(tt.to), nil)
			}

			result, err := svc.ChangeIpObjectStatus(context.Background(), tt.requester, objId, dto.ChangeIpObjectStatusDto{Status: tt.to, Comment: tt.comment})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && result.Status != tt.to {
				t.Fatalf("status = %s, want %s", result.Status, tt.to)
			}
		})
	}
}

func TestChangeIpObjectStatusTrimsComment(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(service.StatusExamination), nil)
	objects.EXPECT().ChangeIpObjectStatus(gomock.Any(), objId, service.StatusExamination, service.StatusRejected, otherId, strPtr("No novelty")).
		Return(objectInStatus(service.StatusRejected), nil)

	input := dto.ChangeIpObjectStatusDto{Status: service.StatusRejected, Comment: "  No novelty  "}
	if _, err := svc.ChangeIpObjectStatus(context.Background(), moderator, objId, input); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestChangeIpObjectStatusEmptyCommentIsNil(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(service.StatusDraft), nil)
	objects.EXPECT().ChangeIpObjectStatus(gomock.Any(), objId, service.StatusDraft, service.StatusFiled, ownerId, nil).
		Return(objectInStatus(service.StatusFiled), nil)

	if _, err := svc.ChangeIpObjectStatus(context.Background(), owner, objId, dto.ChangeIpObjectStatusDto{Status: service.StatusFiled}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestChangeIpObjectStatusConcurrentChange(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(service.StatusDraft), nil)
	objects.EXPECT().ChangeIpObjectStatus(gomock.Any(), objId, service.StatusDraft, service.StatusFiled, ownerId, nil).Return(nil, errs.ErrNotFound)

	_, err := svc.ChangeIpObjectStatus(context.Background(), owner, objId, dto.ChangeIpObjectStatusDto{Status: service.StatusFiled})
	if !errors.Is(err, errs.ErrInvalidStatusTransition) {
		t.Fatalf("expected ErrInvalidStatusTransition, got %v", err)
	}
}

func TestGetIpObjectStatusHistory(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(service.StatusFiled), nil)
	objects.EXPECT().GetIpObjectStatusHistory(gomock.Any(), objId).Return([]*entity.IpObjectStatusChange{
		{Id: "h1", ToStatus: service.StatusDraft, ChangedBy: strPtr(ownerId), ChangedByUsername: strPtr("ivan")},
		{Id: "h2", FromStatus: strPtr(service.StatusDraft), ToStatus: service.StatusFiled},
	}, nil)

	history, err := svc.GetIpObjectStatusHistory(context.Background(), owner, objId)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(history) != 2 || history[0].ChangedBy == nil || history[0].ChangedBy.Username != "ivan" || history[1].ChangedBy != nil {
		t.Fatalf("unexpected history: %+v", history)
	}
}

func TestGetIpObjectStatusHistoryForbiddenForStranger(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(service.StatusFiled), nil)

	if _, err := svc.GetIpObjectStatusHistory(context.Background(), stranger, objId); !errors.Is(err, errs.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestDeleteIpObject(t *testing.T) {
	tests := []struct {
		name       string
		requester  service.Requester
		status     string
		wantDelete bool
		wantErr    error
	}{
		{name: "owner deletes draft", requester: owner, status: service.StatusDraft, wantDelete: true},
		{name: "owner cannot delete filed", requester: owner, status: service.StatusFiled, wantErr: errs.ErrNotEditable},
		{name: "admin deletes granted", requester: admin, status: service.StatusGranted, wantDelete: true},
		{name: "moderator cannot delete", requester: moderator, status: service.StatusDraft, wantErr: errs.ErrForbidden},
		{name: "stranger cannot delete", requester: stranger, status: service.StatusDraft, wantErr: errs.ErrForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, objects := newIpObjectService(t)
			objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(objectInStatus(tt.status), nil)
			if tt.wantDelete {
				objects.EXPECT().DeleteIpObject(gomock.Any(), objId).Return(nil)
			}

			err := svc.DeleteIpObject(context.Background(), tt.requester, objId)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestDeleteIpObjectNotFound(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(nil, errs.ErrNotFound)

	if err := svc.DeleteIpObject(context.Background(), owner, objId); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
