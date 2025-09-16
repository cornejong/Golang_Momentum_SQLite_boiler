package tenant

import (
	"errors"
	"log/slog"
	"net/mail"
	"time"

	"corne.dev/boilerplates/go_momentum/internal/dblite/types"
	"github.com/oklog/ulid/v2"
)

type TenantStatus string

var (
	TenantStatusActive    TenantStatus = "active"
	TenantStatusSuspended TenantStatus = "suspended"
	TenantStatusCancelled TenantStatus = "cancelled"
)

type Tenant struct {
	ID               string       // Ulid v2 string representation
	Name             string       // Tenant name
	Slug             string       // URL-friendly identifier
	DatabaseFilename string       // Only the filename, not full path (e.g., "tenant_123.db")
	Status           TenantStatus // Active, suspended, cancelled
	PlanID           string       // Reference to subscription plan
	OwnerUserID      string       // Reference to the owner user
	ContactEmail     string       // Primary contact email
	ContactName      string       // Primary contact name
	MaxUsers         int          // Maximum number of users allowed
	MaxStorage       int64        // Maximum storage in bytes
	IsActive         types.Bool   // Quick active/inactive flag
	TrialExpiresAt   *time.Time   // When trial expires (if applicable)
	CreatedAt        time.Time
	CreatedBy        string
	UpdatedAt        *time.Time
	UpdatedBy        string
	DeletedAt        *time.Time
	DeletedBy        string
}

// ###################################################
// #                 Constructors
// ###################################################

func NewTenant() *Tenant {
	return &Tenant{
		Status:   TenantStatusActive,
		IsActive: types.Bool(true),
		MaxUsers: 10, // Default limit
	}
}

func NewEmptyTenant() *Tenant {
	return &Tenant{}
}

// ###################################################
// #                   Tenant Funcs
// ###################################################

func (t *Tenant) GetDatabasePath(basePath string) string {
	if basePath == "" {
		basePath = "database"
	}
	return basePath + "/" + t.DatabaseFilename
}

func (t *Tenant) IsTrialExpired() bool {
	if t.TrialExpiresAt == nil {
		return false
	}
	return t.TrialExpiresAt.Before(time.Now())
}

func (t *Tenant) IsActiveStatus() bool {
	return t.Status == TenantStatusActive && bool(t.IsActive)
}

func (t *Tenant) Activate() {
	t.Status = TenantStatusActive
	t.IsActive = types.Bool(true)
	t.UpdatedAt = &time.Time{}
	*t.UpdatedAt = time.Now()
}

func (t *Tenant) Suspend() {
	t.Status = TenantStatusSuspended
	t.IsActive = types.Bool(false)
	t.UpdatedAt = &time.Time{}
	*t.UpdatedAt = time.Now()
}

func (t *Tenant) Cancel() {
	t.Status = TenantStatusCancelled
	t.IsActive = types.Bool(false)
	t.UpdatedAt = &time.Time{}
	*t.UpdatedAt = time.Now()
}

// ###################################################
// #                   Validation
// ###################################################

var (
	ErrInvalidTenantID           = errors.New("invalid tenant id")
	ErrEmptyTenantName           = errors.New("tenant name cannot be empty")
	ErrEmptyTenantSlug           = errors.New("tenant slug cannot be empty")
	ErrEmptyDatabaseFilename     = errors.New("database filename cannot be empty")
	ErrInvalidContactEmail       = errors.New("invalid contact email address")
	ErrEmptyOwnerUserID          = errors.New("owner user id cannot be empty")
	ErrInvalidMaxUsers           = errors.New("max users must be greater than 0")
	ErrInvalidMaxStorage         = errors.New("max storage must be greater than 0")
	ErrExistingTenantWithoutTime = errors.New("missing created at time")
)

func (t *Tenant) Validate() error {
	// If the tenant has an ID, we assume it's an existing tenant
	if t.ID != "" {
		if _, err := ulid.Parse(t.ID); err != nil {
			return errors.Join(ErrInvalidTenantID, err)
		}

		if t.CreatedAt.IsZero() {
			return ErrExistingTenantWithoutTime
		}
	}

	if t.Name == "" {
		return ErrEmptyTenantName
	}

	if t.Slug == "" {
		return ErrEmptyTenantSlug
	}

	if t.DatabaseFilename == "" {
		return ErrEmptyDatabaseFilename
	}

	if t.ContactEmail != "" {
		if _, err := mail.ParseAddress(t.ContactEmail); err != nil {
			return errors.Join(ErrInvalidContactEmail, err)
		}
	}

	if t.OwnerUserID == "" {
		return ErrEmptyOwnerUserID
	}

	if t.MaxUsers <= 0 {
		return ErrInvalidMaxUsers
	}

	if t.MaxStorage <= 0 {
		return ErrInvalidMaxStorage
	}

	// Validate status
	switch t.Status {
	case TenantStatusActive, TenantStatusSuspended, TenantStatusCancelled:
		// Valid status
	default:
		return errors.New("invalid tenant status")
	}

	return nil
}

// SetDatabaseFilename generates a database filename based on tenant ID if not set
func (t *Tenant) SetDatabaseFilename() {
	if t.DatabaseFilename == "" && t.ID != "" {
		t.DatabaseFilename = "tenant_" + t.ID + ".db"
	}
}

// Log tenant information for debugging
func (t *Tenant) LogInfo(message string) {
	slog.Info(message,
		"tenantID", t.ID,
		"tenantName", t.Name,
		"tenantSlug", t.Slug,
		"status", t.Status,
		"isActive", t.IsActive,
	)
}
