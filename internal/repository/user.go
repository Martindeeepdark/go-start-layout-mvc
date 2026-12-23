package repository

import (
	"context"

	"go-start-layout-mvc/internal/model"
	"gorm.io/gorm"
)

// UserRepository 定义用户数据访问接口
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByID(ctx context.Context, id uint) (*model.User, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	Patch(ctx context.Context, id uint, patch UserPatch) (*model.User, error)
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context, page, pageSize int) ([]*model.User, int64, error)
}

// userRepository 用户数据访问实现
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建新的用户仓储实例
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// Create 创建新用户
func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// FindByID 根据 ID 查找用户
func (r *userRepository) FindByID(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByUsername 根据用户名查找用户
func (r *userRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail 根据邮箱查找用户
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UserPatch omits absent fields. Zero is a valid status.
type UserPatch struct {
	Username string
	Email    string
	Status   *int
}

func (p UserPatch) columns() map[string]any {
	fields := make(map[string]any)
	if p.Username != "" {
		fields["username"] = p.Username
	}
	if p.Email != "" {
		fields["email"] = p.Email
	}
	if p.Status != nil {
		fields["status"] = *p.Status
	}
	return fields
}

// Patch reads the response in the same transaction as the targeted write.
// A no-op UPDATE may report zero rows on MySQL. The read distinguishes a
// repeated status change from a missing or soft-deleted user.
func (r *userRepository) Patch(ctx context.Context, id uint, p UserPatch) (*model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		fields := p.columns()
		if len(fields) > 0 {
			q := tx.Model(&model.User{}).Where("id = ?", id)
			if len(fields) == 1 && p.Status != nil {
				q = q.Where("(status IS NULL OR status <> ?)", *p.Status)
			}
			if err := q.Updates(fields).Error; err != nil {
				return err
			}
		}
		return tx.Where("id = ?", id).First(&u).Error
	})
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepository) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&model.User{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// List 分页查询用户列表
func (r *userRepository) List(ctx context.Context, page, pageSize int) ([]*model.User, int64, error) {
	var users []*model.User
	var total int64

	if err := r.db.WithContext(ctx).Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := r.db.WithContext(ctx).Order("id").Offset(offset).Limit(pageSize).Find(&users).Error
	return users, total, err
}
