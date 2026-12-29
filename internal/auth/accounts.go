package auth

import (
	"time"

	"gorm.io/gorm"
)

func (s *Store) Create(id string, role Role) (User, string, error) {
	if !role.IsValid() {
		return User{}, "", errUnknownRole
	}

	a := User{Id: id, Role: role}
	var token string
	if a.Can(LogIn) {
		token, a.Hash = newToken()
	}

	return a, token, s.db.Create(&a).Error
}

func (s *Store) FromHash(hash string) (User, error) {
	if hash == "" {
		return User{}, ErrNoUser
	}

	a, err := find(s.db, "hash = ?", hash)
	if err != nil {
		return User{}, err
	}

	if time.Since(a.LastSeen) < time.Minute {
		return a, nil
	}

	return a, update(s.db, a.Id, "last_seen", time.Now())
}

func (s *Store) Delete(id string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if isLastAdmin(tx, id) {
			return ErrLastAdmin
		}

		return tx.Delete(&User{Id: id}).Error
	})
}

func (s *Store) NewToken(id string) (string, error) {
	token, hash := newToken()
	return token, update(s.db, id, "hash", hash)
}

func (s *Store) SetRole(id string, role Role) error {
	if !role.IsValid() {
		return errUnknownRole
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		a, err := find(tx, "id = ?", id)
		if err != nil {
			return err
		}

		if a.Role == Service || role == Service {
			return ErrFixedRole
		}

		if role != Admin && isLastAdmin(tx, id) {
			return ErrLastAdmin
		}

		return update(tx, id, "role", role)
	})
}

func (s *Store) Move(id, newID string) error {
	return update(s.db, id, "id", newID)
}

func (s *Store) Find(id string) (User, error) {
	return find(s.db, "id = ?", id)
}

func (s *Store) List() ([]User, error) {
	var users []User
	return users, s.db.Find(&users).Error
}

func (s *Store) HasAdmin() bool {
	_, err := find(s.db, "role = ?", Admin)
	return err == nil
}
