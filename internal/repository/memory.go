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

func (r *memory) Create(_ context.Context, user *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range r.users {
		if v.Username == user.Username || v.Email == user.Email {
			return gorm.ErrDuplicatedKey
		}
	}
	r.next++
	user.ID = r.next
	user.CreatedAt = time.Now()
	user.UpdatedAt = user.CreatedAt
	r.users[user.ID] = *user
	return nil
}

func (r *memory) Patch(_ context.Context, id uint, p UserPatch) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	if p.Username == "" && p.Email == "" && (p.Status == nil || *p.Status == u.Status) {
		return &u, nil
	}
	if p.Username != "" {
		u.Username = p.Username
	}
	if p.Email != "" {
		u.Email = p.Email
	}
	if p.Status != nil {
		u.Status = *p.Status
	}
	if p.Username != "" || p.Email != "" {
		for key, other := range r.users {
			if key != id && (other.Username == u.Username || other.Email == u.Email) {
				return nil, gorm.ErrDuplicatedKey
			}
		}
	}
	u.UpdatedAt = time.Now()
	r.users[id] = u
	return &u, nil
}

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
