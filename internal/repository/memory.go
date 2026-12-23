package repository

import (
	"context"
	"sort"
	"sync"
	"time"

	"go-start-layout-mvc/internal/model"
	"gorm.io/gorm"
)

type memory struct {
	mu    sync.RWMutex
	next  uint
	users map[uint]model.User
}

func NewMemory() *Repository { return &Repository{User: &memory{users: make(map[uint]model.User)}} }

func (r *memory) save(user *model.User, create bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !create {
		if _, ok := r.users[user.ID]; !ok {
			return gorm.ErrRecordNotFound
		}
	}
	for id, v := range r.users {
		if (create || id != user.ID) && (v.Username == user.Username || v.Email == user.Email) {
			return gorm.ErrDuplicatedKey
		}
	}
	now := time.Now()
	if create {
		r.next++
		user.ID = r.next
		user.CreatedAt = now
	}
	user.UpdatedAt = now
	r.users[user.ID] = *user
	return nil
}
func (r *memory) Create(_ context.Context, u *model.User) error { return r.save(u, true) }
func (r *memory) Update(_ context.Context, u *model.User) error { return r.save(u, false) }
func (r *memory) Delete(_ context.Context, id uint) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.users[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(r.users, id)
	return nil
}
func (r *memory) find(match func(model.User) bool) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.users {
		if match(u) {
			return &u, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}
func (r *memory) FindByID(_ context.Context, id uint) (*model.User, error) {
	return r.find(func(u model.User) bool { return u.ID == id })
}
func (r *memory) FindByUsername(_ context.Context, name string) (*model.User, error) {
	return r.find(func(u model.User) bool { return u.Username == name })
}
func (r *memory) FindByEmail(_ context.Context, email string) (*model.User, error) {
	return r.find(func(u model.User) bool { return u.Email == email })
}
func (r *memory) List(_ context.Context, page, size int) ([]*model.User, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	total := len(r.users)
	out := []*model.User{}
	if page < 1 || size < 1 || page-1 > total/size {
		return out, int64(total), nil
	}
	ids := make([]uint, 0, total)
	for id := range r.users {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	start := (page - 1) * size
	for _, id := range ids[start : start+min(size, total-start)] {
		u := r.users[id]
		out = append(out, &u)
	}
	return out, int64(total), nil
}
