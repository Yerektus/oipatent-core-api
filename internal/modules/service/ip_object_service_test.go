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
	owner     = service.Requester{UserId: ownerId, Role: "user"}
	stranger  = service.Requester{UserId: otherId, Role: "user"}
	moderator = service.Requester{UserId: otherId, Role: service.RoleModerator}
	admin     = service.Requester{UserId: otherId, Role: service.RoleAdmin}
)

func newIpObjectService(t *testing.T) (*service.IpObjectService, *mocks.MockIpObject) {
	ctrl := gomock.NewController(t)
	objects := mocks.NewMockIpObject(ctrl)
	return service.NewIpObjectService(&repository.Repository{IpObject: objects}), objects
}

func ownedObject() *entity.IpObject {
	return &entity.IpObject{Id: objId, UserId: ownerId, Title: "Engine"}
}

func strPtr(s string) *string {
	return &s
}

func TestGetIpObjectsByUserIdForbiddenForOtherUser(t *testing.T) {
	svc, _ := newIpObjectService(t)

	_, err := svc.GetIpObjectsByUserId(context.Background(), stranger, ownerId, dto.PaginationQuery{})
	if !errors.Is(err, errs.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestGetIpObjectsByUserIdUsesDefaultPage(t *testing.T) {
	svc, objects := newIpObjectService(t)

	objects.EXPECT().GetIpObjectsByUserId(gomock.Any(), ownerId, service.DefaultPageLimit, 0).Return([]*entity.IpObject{ownedObject()}, nil)
	objects.EXPECT().CountIpObjectsByUserId(gomock.Any(), ownerId).Return(42, nil)

	page, err := svc.GetIpObjectsByUserId(context.Background(), owner, ownerId, dto.PaginationQuery{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.IpObjects) != 1 || page.Pagination != (dto.PaginationDto{Limit: service.DefaultPageLimit, Offset: 0, Total: 42}) {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestGetIpObjectsByUserIdAllowedForModerator(t *testing.T) {
	svc, objects := newIpObjectService(t)

	objects.EXPECT().GetIpObjectsByUserId(gomock.Any(), ownerId, 5, 10).Return([]*entity.IpObject{}, nil)
	objects.EXPECT().CountIpObjectsByUserId(gomock.Any(), ownerId).Return(0, nil)

	if _, err := svc.GetIpObjectsByUserId(context.Background(), moderator, ownerId, dto.PaginationQuery{Limit: 5, Offset: 10}); err != nil {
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
			objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(ownedObject(), nil)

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
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(ownedObject(), nil)

	_, err := svc.UpdateIpObject(context.Background(), moderator, objId, dto.UpdateIpObjectDto{Title: strPtr("New title")})
	if !errors.Is(err, errs.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestUpdateIpObjectByOwner(t *testing.T) {
	svc, objects := newIpObjectService(t)
	objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(ownedObject(), nil)
	objects.EXPECT().UpdateIpObject(gomock.Any(), objId, entity.IpObjectUpdate{Title: strPtr("New title")}).
		Return(&entity.IpObject{Id: objId, UserId: ownerId, Title: "New title"}, nil)

	updated, err := svc.UpdateIpObject(context.Background(), owner, objId, dto.UpdateIpObjectDto{Title: strPtr("New title")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Title != "New title" {
		t.Fatalf("unexpected title: %s", updated.Title)
	}
}

func TestDeleteIpObject(t *testing.T) {
	tests := []struct {
		name       string
		requester  service.Requester
		wantDelete bool
		wantErr    error
	}{
		{name: "owner", requester: owner, wantDelete: true},
		{name: "admin", requester: admin, wantDelete: true},
		{name: "moderator", requester: moderator, wantErr: errs.ErrForbidden},
		{name: "stranger", requester: stranger, wantErr: errs.ErrForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, objects := newIpObjectService(t)
			objects.EXPECT().GetIpObjectsById(gomock.Any(), objId).Return(ownedObject(), nil)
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
