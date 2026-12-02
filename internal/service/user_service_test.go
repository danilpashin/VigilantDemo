package service

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"vigilant/internal/models"
)

type profileTestRepository struct {
	user *models.User
}

func (r *profileTestRepository) CreateUser(context.Context, *models.User) error   { return nil }
func (r *profileTestRepository) ListUsers(context.Context) ([]models.User, error) { return nil, nil }
func (r *profileTestRepository) GetUser(_ context.Context, id int) (*models.User, error) {
	if r.user == nil || r.user.ID != id {
		return nil, errors.New("user not found")
	}
	copy := *r.user
	return &copy, nil
}
func (r *profileTestRepository) GetUserRoleName(context.Context, int) (string, error) { return "", nil }
func (r *profileTestRepository) GetUserByLogin(context.Context, string) (*models.User, error) {
	return nil, nil
}
func (r *profileTestRepository) UpdateUser(context.Context, int, *models.User) error { return nil }
func (r *profileTestRepository) UpdateOwnProfile(_ context.Context, id int, profile *models.User, passwordHash *string) error {
	if r.user == nil || r.user.ID != id {
		return errors.New("user not found")
	}
	r.user.Name = profile.Name
	r.user.Login = profile.Login
	if passwordHash != nil {
		r.user.PasswordHash = *passwordHash
	}
	return nil
}
func (r *profileTestRepository) DeleteUser(context.Context, int) error { return nil }

func TestUpdateOwnProfileChangesNameAndLoginWithoutChangingRoleOrPassword(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("correct horse"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repository := &profileTestRepository{user: &models.User{
		ID: 42, Name: "Old Name", Login: "old-login", RoleID: 5, PasswordHash: string(passwordHash),
	}}
	service := NewUserService(repository)
	if err := service.UpdateOwnProfile(context.Background(), 42, &models.User{
		Name: "  New Name ", Login: "  new-login  ",
	}, "", ""); err != nil {
		t.Fatalf("UpdateOwnProfile() error = %v", err)
	}
	if repository.user.Name != "New Name" || repository.user.Login != "new-login" || repository.user.RoleID != 5 {
		t.Fatalf("saved profile = %+v; want trimmed fields and unchanged role", repository.user)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repository.user.PasswordHash), []byte("correct horse")); err != nil {
		t.Fatalf("password changed unexpectedly: %v", err)
	}
}

func TestUpdateOwnProfileRequiresCurrentPasswordToChangePassword(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("correct horse"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repository := &profileTestRepository{user: &models.User{
		ID: 42, Name: "User", Login: "user", RoleID: 2, PasswordHash: string(passwordHash),
	}}
	service := NewUserService(repository)
	profile := &models.User{Name: "User", Login: "user"}
	if err := service.UpdateOwnProfile(context.Background(), 42, profile, "wrong", "new-password"); !errors.Is(err, ErrInvalidCurrentPassword) {
		t.Fatalf("UpdateOwnProfile() error = %v, want ErrInvalidCurrentPassword", err)
	}
	if err := service.UpdateOwnProfile(context.Background(), 42, profile, "correct horse", "new-password"); err != nil {
		t.Fatalf("UpdateOwnProfile() error = %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repository.user.PasswordHash), []byte("new-password")); err != nil {
		t.Fatalf("new password was not saved: %v", err)
	}
}
