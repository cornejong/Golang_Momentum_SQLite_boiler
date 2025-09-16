package user

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"corne.dev/boilerplates/go_momentum/internal/dblite"
	"github.com/oklog/ulid/v2"
)

var (
	ErrAffectedMoreRowsThanExpected = errors.New("affected more rows than expected")
)

type UserRepository struct {
	db *dblite.Database
}

func NewUserRepository(db *dblite.Database) UserRepository {
	return UserRepository{db: db}
}

// ###################################################
// #                 Finding Users
// ###################################################
func (ur *UserRepository) FindUserByID(userID string) (*User, error) {
	return ur.querySingle(`SELECT * FROM users WHERE id = ? LIMIT 1;`, userID)
}

func (ur *UserRepository) FindUserByEmail(email string) (*User, error) {
	return ur.querySingle(`SELECT * FROM users WHERE email = ? LIMIT 1;`, email)
}

func (ur *UserRepository) FindAllUsers() ([]*User, error) {
	return ur.queryMany(`SELECT * FROM users WHERE deleted_at IS NULL;`)
}

func (ur *UserRepository) FindAllUsersIncludingDeleted() ([]*User, error) {
	return ur.queryMany(`SELECT * FROM users;`)
}

func (ur *UserRepository) FindAllDeletedUsers() ([]*User, error) {
	return ur.queryMany(`SELECT * FROM users WHERE deleted_at IS NOT NULL;`)
}

// ###################################################
// #              Storing Users
// ###################################################
func (ur *UserRepository) StoreUser(transaction *sql.Tx, user *User) error {
	if err := user.Validate(); err != nil {
		return fmt.Errorf("user validation failed: %w", err)
	}

	if user.ID == "" {
		user.ID = ulid.Make().String()
	}

	user.CreatedAt = time.Now()

	result, err := ur.db.Insert("users", UserToRowData(user), transaction)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return ErrAffectedMoreRowsThanExpected
	}

	return nil
}

// ###################################################
// #              Updating Users
// ###################################################

func (ur *UserRepository) UpdateUser(transaction *sql.Tx, user *User) error {
	if err := user.Validate(); err != nil {
		return fmt.Errorf("user validation failed: %w", err)
	}

	result, err := ur.db.Update("users", "id = '"+user.ID+"'", UserToRowData(user), transaction)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return ErrAffectedMoreRowsThanExpected
	}

	return nil
}

func (ur *UserRepository) PartialUpdateUser(transaction *sql.Tx, user *User, fields []string) error {
	if err := user.Validate(); err != nil {
		return fmt.Errorf("user validation failed: %w", err)
	}

	fieldMap, err := dblite.DataMapSubset(UserToRowData(user), fields)
	if err != nil {
		return err
	}

	result, err := ur.db.Update("users", "id = '"+user.ID+"'", fieldMap, transaction)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return ErrAffectedMoreRowsThanExpected
	}

	return nil
}

// ###################################################
// #              Deleting Users
// ###################################################

func (ur *UserRepository) DeleteUser(userID, deletedBy string) error {
	now := time.Now()
	result, err := ur.db.Exec(
		"UPDATE users SET deleted_at = ?, deleted_by = ? WHERE id = ? AND deleted_at IS NULL;",
		now, deletedBy, userID,
	)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return ErrAffectedMoreRowsThanExpected
	}

	return nil
}

// ###################################################
// #              Destroying Users
// ###################################################

func (ur *UserRepository) DestroyUser(userID string) error {
	result, err := ur.db.Exec("DELETE FROM users WHERE id = ?;", userID)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return ErrAffectedMoreRowsThanExpected
	}

	return nil
}

// ###################################################
// #                   Util Funcs
// ###################################################

func (ur *UserRepository) querySingle(query string, args ...any) (*User, error) {
	rows, err := ur.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	user, err := UserScanRow(rows)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (ur *UserRepository) queryMany(query string, args ...any) ([]*User, error) {
	rows, err := ur.db.Query(query, args...)
	if err != nil {
		return nil, err
	}

	var users []*User
	for rows.Next() {
		user, err := UserScanRow(rows)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, nil
}

// ###################################################
// #            DB Interaction Funcs
// ###################################################

func UserToFieldMap(u *User) dblite.FieldMap {
	return dblite.FieldMap{
		"id":                  &u.ID,
		"locale":              &u.Locale,
		"type":                &u.Type,
		"contact_person_id":   &u.ContactPersonID,
		"role_id":             &u.RoleID,
		"email":               &u.EMail,
		"email_verified_at":   &u.EMailVerifiedAt,
		"first_name":          &u.FirstName,
		"last_name":           &u.LastName,
		"password":            &u.Password,
		"avatar_file_id":      &u.AvatarFileID,
		"avatar_location":     &u.AvatarLocation,
		"totp_method":         &u.TOTPMethod,
		"totp_secret":         &u.TOTPSecret,
		"totp_recovery_codes": &u.TOTPRecoveryCodes,
		"totp_verified":       &u.TOTPVerified,
		"auth_mode":           &u.AuthMode,
		"login_attempts":      &u.LoginAttempts,
		"locked_until":        &u.LockedUntil,
		"finished_onboarding": &u.FinishedOnboarding,
		"onboarding_step":     &u.OnboardingStep,
		"created_at":          &u.CreatedAt,
		"created_by":          &u.CreatedBy,
		"deleted_at":          &u.DeletedAt,
		"deleted_by":          &u.DeletedBy,
	}
}

func UserToRowData(u *User) dblite.DataMap {
	return dblite.DataMap{
		"id":                  u.ID,
		"locale":              u.Locale,
		"type":                u.Type,
		"contact_person_id":   u.ContactPersonID,
		"role_id":             u.RoleID,
		"email":               u.EMail,
		"email_verified_at":   u.EMailVerifiedAt,
		"first_name":          u.FirstName,
		"last_name":           u.LastName,
		"password":            u.Password,
		"avatar_file_id":      u.AvatarFileID,
		"avatar_location":     u.AvatarLocation,
		"totp_method":         u.TOTPMethod,
		"totp_secret":         u.TOTPSecret,
		"totp_recovery_codes": u.TOTPRecoveryCodes,
		"totp_verified":       u.TOTPVerified,
		"auth_mode":           u.AuthMode,
		"login_attempts":      u.LoginAttempts,
		"locked_until":        u.LockedUntil,
		"finished_onboarding": u.FinishedOnboarding,
		"onboarding_step":     u.OnboardingStep,
		"created_at":          u.CreatedAt,
		"created_by":          u.CreatedBy,
		"deleted_at":          u.DeletedAt,
		"deleted_by":          u.DeletedBy,
	}
}

func UserScanRow(scannable dblite.Scannable) (*User, error) {
	user := NewEmptyUser()

	if _, err := dblite.ScanWithMap(scannable, UserToFieldMap(user)); err != nil {
		return nil, err
	}

	return user, nil
}
