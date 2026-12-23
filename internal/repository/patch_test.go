package repository

import (
	"context"
	"errors"
	"go-start-layout-mvc/internal/model"
	"gorm.io/gorm"
	"testing"
)

func TestPartialWrites(t *testing.T) {
	ctx := context.Background()
	repo := NewMemory().User
	u := model.User{Username: "alex", Email: "old@example.org", Status: model.UserActive}
	if err := repo.Create(ctx, &u); err != nil {
		t.Fatal(err)
	}
	zero := model.UserDisabled
	changes := []UserPatch{{Email: "new@example.org"}, {Status: &zero}}
	done := make(chan error, 2)
	for _, p := range changes {
		go func() { _, err := repo.Patch(ctx, u.ID, p); done <- err }()
	}
	for range changes {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.FindByID(ctx, u.ID)
	if err != nil || got.Email != "new@example.org" || got.Status != zero {
		t.Fatal(got, err)
	}
	again, err := repo.Patch(ctx, u.ID, changes[1])
	if err != nil || !again.UpdatedAt.Equal(got.UpdatedAt) {
		t.Fatal(again, err)
	}
	if _, err := repo.Patch(ctx, 999, changes[1]); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatal(err)
	}
	fields := changes[1].columns()
	if len(fields) != 1 || fields["status"] != zero {
		t.Fatal(fields)
	}
}
