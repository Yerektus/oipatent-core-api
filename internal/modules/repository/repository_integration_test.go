//go:build integration

package repository_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"server/internal/common/entity"
	"server/internal/common/errs"
	"server/internal/modules/repository"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var testDB *sqlx.DB

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx := context.Background()

	container, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("oipatent_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		log.Printf("failed to start postgres container: %s", err)
		return 1
	}
	defer func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			log.Printf("failed to terminate container: %s", err)
		}
	}()

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Printf("failed to get connection string: %s", err)
		return 1
	}

	testDB, err = sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Printf("failed to connect: %s", err)
		return 1
	}
	defer testDB.Close()

	for _, step := range []string{"up", "down", "up"} {
		if err := applyMigrations(testDB, step); err != nil {
			log.Printf("migrations %s failed: %s", step, err)
			return 1
		}
	}

	return m.Run()
}

func applyMigrations(db *sqlx.DB, direction string) error {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "schema", "*."+direction+".sql"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("no migration files found")
	}

	sort.Strings(files)
	if direction == "down" {
		sort.Sort(sort.Reverse(sort.StringSlice(files)))
	}

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(file), err)
		}
	}

	return nil
}

func resetDB(t *testing.T) {
	t.Helper()
	if _, err := testDB.Exec("TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

func createUser(t *testing.T, repo *repository.UserPostgres, username string) *entity.User {
	t.Helper()
	user := &entity.User{
		Firstname: "Test",
		Lastname:  "User",
		Username:  username,
		Email:     strings.ToLower(username) + "@example.com",
		Password:  "hash",
	}
	if err := repo.CreateUser(context.Background(), user); err != nil {
		t.Fatalf("CreateUser(%s): %v", username, err)
	}
	return user
}

func TestUserUsernameIsCaseInsensitive(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	users := repository.NewUserPostgres(testDB)

	created := createUser(t, users, "Ivan")
	if created.Role != "user" {
		t.Fatalf("default role = %q, want user", created.Role)
	}

	found, err := users.GetUserByUsername(ctx, "ivan")
	if err != nil {
		t.Fatalf("GetUserByUsername: %v", err)
	}
	if found.Id != created.Id {
		t.Fatalf("found %s, want %s", found.Id, created.Id)
	}

	if _, err := users.GetUserByUsername(ctx, "%"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("wildcard username: expected ErrNotFound, got %v", err)
	}

	duplicate := &entity.User{Firstname: "A", Lastname: "B", Username: "IVAN", Email: "other@example.com", Password: "hash"}
	if err := users.CreateUser(ctx, duplicate); !errors.Is(err, errs.ErrAlreadyExists) {
		t.Fatalf("duplicate username: expected ErrAlreadyExists, got %v", err)
	}
}

func TestUserGetByIdErrors(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	users := repository.NewUserPostgres(testDB)

	if _, err := users.GetUserById(ctx, uuid.NewString()); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("unknown id: expected ErrNotFound, got %v", err)
	}
	if _, err := users.GetUserById(ctx, "not-a-uuid"); !errors.Is(err, errs.ErrInvalidInput) {
		t.Fatalf("invalid id: expected ErrInvalidInput, got %v", err)
	}
}

func TestIpObjectCRUDAndPagination(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	users := repository.NewUserPostgres(testDB)
	objects := repository.NewIpObjectPostgres(testDB)

	owner := createUser(t, users, "owner")

	var ids []string
	for i := range 3 {
		obj := &entity.IpObject{
			UserId:       owner.Id,
			Title:        fmt.Sprintf("Object %d", i),
			Description:  "Long enough description",
			Jurisdiction: "KZ",
			PatentType:   "invention",
		}
		if err := objects.CreateIpObject(ctx, obj); err != nil {
			t.Fatalf("CreateIpObject: %v", err)
		}
		ids = append(ids, obj.Id)
		time.Sleep(5 * time.Millisecond)
	}

	page, err := objects.ListIpObjects(ctx, entity.IpObjectFilter{UserId: owner.Id}, 2, 0)
	if err != nil {
		t.Fatalf("ListIpObjects: %v", err)
	}
	if len(page) != 2 || page[0].Id != ids[2] || page[1].Id != ids[1] {
		t.Fatalf("unexpected first page order: %v", page)
	}

	rest, err := objects.ListIpObjects(ctx, entity.IpObjectFilter{UserId: owner.Id}, 2, 2)
	if err != nil {
		t.Fatalf("ListIpObjects offset: %v", err)
	}
	if len(rest) != 1 || rest[0].Id != ids[0] {
		t.Fatalf("unexpected second page: %v", rest)
	}

	total, err := objects.CountIpObjects(ctx, entity.IpObjectFilter{UserId: owner.Id})
	if err != nil || total != 3 {
		t.Fatalf("CountIpObjects = %d, %v; want 3", total, err)
	}

	before, err := objects.GetIpObjectsById(ctx, ids[0])
	if err != nil {
		t.Fatalf("GetIpObjectsById: %v", err)
	}

	time.Sleep(10 * time.Millisecond)
	newTitle := "Renamed"
	newType := "industrial_design"
	updated, err := objects.UpdateIpObject(ctx, ids[0], "draft", entity.IpObjectUpdate{Title: &newTitle, PatentType: &newType})
	if err != nil {
		t.Fatalf("UpdateIpObject: %v", err)
	}
	if updated.Title != newTitle || updated.PatentType != newType || updated.Description != before.Description {
		t.Fatalf("unexpected update result: %+v", updated)
	}
	if !updated.UpdatedAt.After(before.UpdatedAt) {
		t.Fatalf("updated_at was not bumped: before %v, after %v", before.UpdatedAt, updated.UpdatedAt)
	}

	badType := "trademark"
	if _, err := objects.UpdateIpObject(ctx, ids[0], "draft", entity.IpObjectUpdate{PatentType: &badType}); !errors.Is(err, errs.ErrInvalidInput) {
		t.Fatalf("invalid patent type: expected ErrInvalidInput, got %v", err)
	}

	if _, err := objects.UpdateIpObject(ctx, uuid.NewString(), "draft", entity.IpObjectUpdate{Title: &newTitle}); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("update unknown: expected ErrNotFound, got %v", err)
	}

	if err := objects.DeleteIpObject(ctx, ids[0]); err != nil {
		t.Fatalf("DeleteIpObject: %v", err)
	}
	if err := objects.DeleteIpObject(ctx, ids[0]); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("second delete: expected ErrNotFound, got %v", err)
	}
	if _, err := objects.GetIpObjectsById(ctx, ids[0]); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("get deleted: expected ErrNotFound, got %v", err)
	}
}

func TestRefreshTokenRevocation(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	users := repository.NewUserPostgres(testDB)
	tokens := repository.NewRefreshTokenPostgres(testDB)

	user := createUser(t, users, "session")
	other := createUser(t, users, "other")

	active := &entity.RefreshToken{Id: uuid.NewString(), UserId: user.Id, ExpiresAt: time.Now().Add(time.Hour)}
	expired := &entity.RefreshToken{Id: uuid.NewString(), UserId: user.Id, ExpiresAt: time.Now().Add(-time.Hour)}
	second := &entity.RefreshToken{Id: uuid.NewString(), UserId: user.Id, ExpiresAt: time.Now().Add(time.Hour)}
	for _, token := range []*entity.RefreshToken{active, expired, second} {
		if err := tokens.CreateRefreshToken(ctx, token); err != nil {
			t.Fatalf("CreateRefreshToken: %v", err)
		}
	}

	if ok, err := tokens.RevokeRefreshToken(ctx, active.Id, other.Id); err != nil || ok {
		t.Fatalf("revoke with wrong user = %v, %v; want false", ok, err)
	}
	if ok, err := tokens.RevokeRefreshToken(ctx, active.Id, user.Id); err != nil || !ok {
		t.Fatalf("first revoke = %v, %v; want true", ok, err)
	}
	if ok, err := tokens.RevokeRefreshToken(ctx, active.Id, user.Id); err != nil || ok {
		t.Fatalf("second revoke = %v, %v; want false", ok, err)
	}
	if ok, err := tokens.RevokeRefreshToken(ctx, expired.Id, user.Id); err != nil || ok {
		t.Fatalf("revoke expired = %v, %v; want false", ok, err)
	}

	if err := tokens.RevokeAllUserRefreshTokens(ctx, user.Id); err != nil {
		t.Fatalf("RevokeAllUserRefreshTokens: %v", err)
	}
	if ok, err := tokens.RevokeRefreshToken(ctx, second.Id, user.Id); err != nil || ok {
		t.Fatalf("revoke after revoke-all = %v, %v; want false", ok, err)
	}
}

func createObject(t *testing.T, objects *repository.IpObjectPostgres, userId string, title string) *entity.IpObject {
	t.Helper()
	obj := &entity.IpObject{
		UserId:       userId,
		Title:        title,
		Description:  "Long enough description",
		Jurisdiction: "KZ",
		PatentType:   "invention",
	}
	if err := objects.CreateIpObject(context.Background(), obj); err != nil {
		t.Fatalf("CreateIpObject: %v", err)
	}
	time.Sleep(5 * time.Millisecond)
	return obj
}

func TestIpObjectStatusWorkflow(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	users := repository.NewUserPostgres(testDB)
	objects := repository.NewIpObjectPostgres(testDB)

	owner := createUser(t, users, "applicant")
	reviewer := createUser(t, users, "reviewer")

	obj := createObject(t, objects, owner.Id, "Status test")
	if obj.Status != "draft" {
		t.Fatalf("new object status = %q, want draft", obj.Status)
	}

	filed, err := objects.ChangeIpObjectStatus(ctx, obj.Id, "draft", "filed", owner.Id, nil)
	if err != nil {
		t.Fatalf("draft -> filed: %v", err)
	}
	if filed.Status != "filed" {
		t.Fatalf("status = %q, want filed", filed.Status)
	}

	if _, err := objects.ChangeIpObjectStatus(ctx, obj.Id, "draft", "withdrawn", owner.Id, nil); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("stale from status: expected ErrNotFound, got %v", err)
	}

	title := "Changed after filing"
	if _, err := objects.UpdateIpObject(ctx, obj.Id, "draft", entity.IpObjectUpdate{Title: &title}); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("update of filed object with draft guard: expected ErrNotFound, got %v", err)
	}

	comment := "Taken for review"
	if _, err := objects.ChangeIpObjectStatus(ctx, obj.Id, "filed", "examination", reviewer.Id, &comment); err != nil {
		t.Fatalf("filed -> examination: %v", err)
	}

	history, err := objects.GetIpObjectStatusHistory(ctx, obj.Id)
	if err != nil {
		t.Fatalf("GetIpObjectStatusHistory: %v", err)
	}
	if len(history) != 3 {
		t.Fatalf("history length = %d, want 3", len(history))
	}

	first, second, third := history[0], history[1], history[2]
	if first.FromStatus != nil || first.ToStatus != "draft" || first.ChangedByUsername == nil || *first.ChangedByUsername != "applicant" {
		t.Fatalf("unexpected creation entry: %+v", first)
	}
	if second.FromStatus == nil || *second.FromStatus != "draft" || second.ToStatus != "filed" || second.Comment != nil {
		t.Fatalf("unexpected filing entry: %+v", second)
	}
	if third.ToStatus != "examination" || third.Comment == nil || *third.Comment != comment || third.ChangedBy == nil || *third.ChangedBy != reviewer.Id {
		t.Fatalf("unexpected examination entry: %+v", third)
	}

	if _, err := testDB.Exec("DELETE FROM users WHERE id = $1", reviewer.Id); err != nil {
		t.Fatalf("delete reviewer: %v", err)
	}
	history, err = objects.GetIpObjectStatusHistory(ctx, obj.Id)
	if err != nil {
		t.Fatalf("GetIpObjectStatusHistory after user delete: %v", err)
	}
	if len(history) != 3 || history[2].ChangedBy != nil || history[2].ChangedByUsername != nil {
		t.Fatalf("history entry of deleted user should keep the change without the user: %+v", history[2])
	}

	if err := objects.DeleteIpObject(ctx, obj.Id); err != nil {
		t.Fatalf("DeleteIpObject: %v", err)
	}
	var left int
	if err := testDB.Get(&left, "SELECT COUNT(*) FROM ip_object_status_history WHERE ip_object_id = $1", obj.Id); err != nil || left != 0 {
		t.Fatalf("history rows after delete = %d, %v; want 0", left, err)
	}
}

func TestListIpObjectsFilters(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	users := repository.NewUserPostgres(testDB)
	objects := repository.NewIpObjectPostgres(testDB)

	alice := createUser(t, users, "alice")
	bob := createUser(t, users, "bob")

	aliceDraft := createObject(t, objects, alice.Id, "Alice draft")
	aliceFiled := createObject(t, objects, alice.Id, "Alice filed")
	bobFiled := createObject(t, objects, bob.Id, "Bob filed")

	for _, obj := range []*entity.IpObject{aliceFiled, bobFiled} {
		if _, err := objects.ChangeIpObjectStatus(ctx, obj.Id, "draft", "filed", obj.UserId, nil); err != nil {
			t.Fatalf("file %s: %v", obj.Title, err)
		}
	}

	tests := []struct {
		name   string
		filter entity.IpObjectFilter
		want   []string
	}{
		{name: "all", filter: entity.IpObjectFilter{}, want: []string{bobFiled.Id, aliceFiled.Id, aliceDraft.Id}},
		{name: "filed", filter: entity.IpObjectFilter{Status: "filed"}, want: []string{bobFiled.Id, aliceFiled.Id}},
		{name: "alice", filter: entity.IpObjectFilter{UserId: alice.Id}, want: []string{aliceFiled.Id, aliceDraft.Id}},
		{name: "alice draft", filter: entity.IpObjectFilter{UserId: alice.Id, Status: "draft"}, want: []string{aliceDraft.Id}},
		{name: "nothing granted", filter: entity.IpObjectFilter{Status: "granted"}, want: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, err := objects.ListIpObjects(ctx, tt.filter, 10, 0)
			if err != nil {
				t.Fatalf("ListIpObjects: %v", err)
			}
			got := make([]string, 0, len(list))
			for _, obj := range list {
				got = append(got, obj.Id)
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Fatalf("ids = %v, want %v", got, tt.want)
			}

			total, err := objects.CountIpObjects(ctx, tt.filter)
			if err != nil || total != len(tt.want) {
				t.Fatalf("CountIpObjects = %d, %v; want %d", total, err, len(tt.want))
			}
		})
	}
}
