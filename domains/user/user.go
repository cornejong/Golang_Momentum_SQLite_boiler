package user

import (
	"errors"
	"log/slog"
	"net/mail"
	"time"

	"corne.dev/boilerplates/go_momentum/internal/dblite/types"
	util "corne.dev/boilerplates/go_momentum/internal/utils"
	"github.com/matthewhartstonge/argon2"
	"github.com/oklog/ulid/v2"
)

type AuthMode string
type UserType string

var (
	Argon argon2.Config = argon2.DefaultConfig()

	AuthModeEmailPassword AuthMode = "email-password"
	// Unsupported for now:
	AuthModeMagicLink       AuthMode = "magic-link"
	AuthModeOpenIDGoogle    AuthMode = "openid:google"
	AuthModeOpenIDMicrosoft AuthMode = "openid:microsoft"

	UserTypeUser     UserType = "user"
	UserTypeCustomer UserType = "customer"
)

type User struct {
	ID                 string // Ulid v2 string representation
	Locale             string
	Type               UserType
	ContactPersonID    string
	RoleID             string
	EMail              string
	EMailVerifiedAt    time.Time
	FirstName          string
	LastName           string
	Password           string
	AvatarFileID       string
	AvatarLocation     string
	TOTPMethod         string
	TOTPSecret         string
	TOTPRecoveryCodes  string
	TOTPVerified       types.Bool
	AuthMode           AuthMode
	LoginAttempts      int
	LockedUntil        *time.Time
	FinishedOnboarding types.Bool
	OnboardingStep     string
	CreatedAt          time.Time
	CreatedBy          string
	DeletedAt          *time.Time
	DeletedBy          string
}

// ###################################################
// #                 Constructors
// ###################################################

func NewUser() *User {
	return &User{
		Type: UserTypeUser,
	}
}

func NewEmptyUser() *User {
	return &User{}
}

// ###################################################
// #                   User Funcs
// ###################################################

func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

func (u User) GetLocale() string {
	if u.Locale == "" {
		return "nl_NL"
	}

	return u.Locale
}

func (u *User) AcceptsPassword(password util.SecretString) bool {
	ok, err := argon2.VerifyEncoded([]byte(password.Reveal()), []byte(u.Password))
	if err != nil {
		slog.Error("[UserDomain][AcceptsPassword] Error while verifying password",
			"error", err, "user", u.ID, "suppliedPassword", password, "userPassword", u.Password,
		)
		return false
	}

	return ok
}

func (u *User) SetPassword(password util.SecretString) error {
	encoded, err := Argon.HashEncoded([]byte(password.Reveal()))
	if err != nil {
		return err
	}

	u.Password = string(encoded)

	return nil
}

// ###################################################
// #                   Validation
// ###################################################
var (
	ErrInvalidID                   = errors.New("invalid id")
	ErrEmptyFirstName              = errors.New("first name can not be empty")
	ErrEmptyLastName               = errors.New("last name can not be empty")
	ErrInvalidEMail                = errors.New("invalid email address")
	ErrExistingWithoutCreationTime = errors.New("missing created at time")
	ErrNoPassword                  = errors.New("no password")
)

func (u *User) Validate() error {
	// If the user has an ID, we assume its an existing user
	if u.ID != "" {
		if _, err := ulid.Parse(u.ID); err != nil {
			return errors.Join(ErrInvalidID, err)
		}

		if u.CreatedAt.IsZero() {
			return ErrExistingWithoutCreationTime
		}
	}

	if u.FirstName == "" {
		return ErrEmptyFirstName
	}

	if u.LastName == "" {
		return ErrEmptyLastName
	}

	if _, err := mail.ParseAddress(u.EMail); err != nil {
		return errors.Join(ErrInvalidEMail, err)
	}

	if u.Password == "" {
		return ErrNoPassword
	}

	return nil
}
