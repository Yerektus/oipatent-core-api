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

	page, err := objects.GetIpObjectsByUserId(ctx, owner.Id, 2, 0)
	if err != nil {
		t.Fatalf("GetIpObjectsByUserId: %v", err)
	}
	if len(page) != 2 || page[0].Id != ids[2] || page[1].Id != ids[1] {
		t.Fatalf("unexpected first page order: %v", page)
	}

	rest, err := objects.GetIpObjectsByUserId(ctx, owner.Id, 2, 2)
	if err != nil {
		t.Fatalf("GetIpObjectsByUserId offset: %v", err)
	}
	if len(rest) != 1 || rest[0].Id != ids[0] {
		t.Fatalf("unexpected second page: %v", rest)
	}

	total, err := objects.CountIpObjectsByUserId(ctx, owner.Id)
	if err != nil || total != 3 {
		t.Fatalf("CountIpObjectsByUserId = %d, %v; want 3", total, err)
	}

	before, err := objects.GetIpObjectsById(ctx, ids[0])
	if err != nil {
		t.Fatalf("GetIpObjectsById: %v", err)
	}

	time.Sleep(10 * time.Millisecond)
	newTitle := "Renamed"
	newType := "industrial_design"
	updated, err := objects.UpdateIpObject(ctx, ids[0], entity.IpObjectUpdate{Title: &newTitle, PatentType: &newType})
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
	if _, err := objects.UpdateIpObject(ctx, ids[0], entity.IpObjectUpdate{PatentType: &badType}); !errors.Is(err, errs.ErrInvalidInput) {
		t.Fatalf("invalid patent type: expected ErrInvalidInput, got %v", err)
	}

	if _, err := objects.UpdateIpObject(ctx, uuid.NewString(), entity.IpObjectUpdate{Title: &newTitle}); !errors.Is(err, errs.ErrNotFound) {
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
