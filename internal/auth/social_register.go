package auth

import (
	"fmt"
	"strings"
	"time"

	"github.com/artalkjs/artalk/v2/internal/dao"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/internal/utils"
	"gorm.io/gorm"
)

func RegisterSocialUser(d *dao.Dao, u SocialUser) (entity.AuthIdentity, error) {
	name := strings.TrimSpace(u.Name)
	email := strings.TrimSpace(u.Email)
	if u.Provider == "" || strings.TrimSpace(u.RemoteUID) == "" {
		return entity.AuthIdentity{}, fmt.Errorf("incomplete social identity")
	}
	if name == "" {
		return entity.AuthIdentity{}, fmt.Errorf("cannot fetch user name from social identity provider")
	}
	if email == "" {
		return entity.AuthIdentity{}, fmt.Errorf("cannot fetch user email from social identity provider")
	}
	if !utils.ValidateEmail(email) {
		return entity.AuthIdentity{}, fmt.Errorf("email is invalid which fetched from social identity provider")
	}

	var expiresAt *time.Time
	if !u.ExpiresAt.IsZero() {
		expiresAt = &u.ExpiresAt
	}

	var user entity.User
	var authIdentity entity.AuthIdentity
	err := d.DB().Transaction(func(tx *gorm.DB) error {
		// A provider profile is not proof of ownership of an existing Artalk
		// account, even when its name and email match. Always start a dedicated
		// account; the identity table is the source of truth on later logins.
		user = entity.User{Name: name, Email: email}
		if utils.ValidateURL(u.Link) {
			user.Link = u.Link
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		now := time.Now()
		authIdentity = entity.AuthIdentity{
			Provider:    u.Provider,
			RemoteUID:   u.RemoteUID,
			UserID:      user.ID,
			Token:       u.AccessToken,
			ConfirmedAt: &now,
			ExpiresAt:   expiresAt,
		}
		return tx.Create(&authIdentity).Error
	})
	if err != nil {
		// The unique indexes make a concurrent login or a provider-side account
		// change observable here. Reuse the existing link instead of failing the
		// login; the account was already selected by the same identity rules.
		if existing := d.FindAuthIdentityByRemoteUID(u.Provider, u.RemoteUID); !existing.IsEmpty() {
			return existing, nil
		}
		return entity.AuthIdentity{}, err
	}
	d.CacheAction(func(c *dao.DaoCache) { c.UserCacheDel(&user) })

	return authIdentity, nil
}
