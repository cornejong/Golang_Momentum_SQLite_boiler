package tenant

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

type TenantRepository struct {
	db *dblite.Database
}

func NewTenantRepository(db *dblite.Database) TenantRepository {
	return TenantRepository{db: db}
}

// ###################################################
// #                 Finding Tenants
// ###################################################

func (tr *TenantRepository) FindTenantByID(tenantID string) (*Tenant, error) {
	return tr.querySingle(`SELECT * FROM tenants WHERE id = ? LIMIT 1;`, tenantID)
}

func (tr *TenantRepository) FindTenantBySlug(slug string) (*Tenant, error) {
	return tr.querySingle(`SELECT * FROM tenants WHERE slug = ? LIMIT 1;`, slug)
}

func (tr *TenantRepository) FindTenantByOwnerUserID(ownerUserID string) (*Tenant, error) {
	return tr.querySingle(`SELECT * FROM tenants WHERE owner_user_id = ? LIMIT 1;`, ownerUserID)
}

func (tr *TenantRepository) FindAllTenants() ([]*Tenant, error) {
	return tr.queryMany(`SELECT * FROM tenants WHERE deleted_at IS NULL;`)
}

func (tr *TenantRepository) FindAllActiveTenants() ([]*Tenant, error) {
	return tr.queryMany(`SELECT * FROM tenants WHERE deleted_at IS NULL AND status = 'active' AND is_active = 1;`)
}

func (tr *TenantRepository) FindAllTenantsIncludingDeleted() ([]*Tenant, error) {
	return tr.queryMany(`SELECT * FROM tenants;`)
}

func (tr *TenantRepository) FindAllDeletedTenants() ([]*Tenant, error) {
	return tr.queryMany(`SELECT * FROM tenants WHERE deleted_at IS NOT NULL;`)
}

func (tr *TenantRepository) FindTenantsByStatus(status TenantStatus) ([]*Tenant, error) {
	return tr.queryMany(`SELECT * FROM tenants WHERE deleted_at IS NULL AND status = ?;`, status)
}

func (tr *TenantRepository) FindExpiredTrialTenants() ([]*Tenant, error) {
	now := time.Now()
	return tr.queryMany(`SELECT * FROM tenants WHERE deleted_at IS NULL AND trial_expires_at IS NOT NULL AND trial_expires_at < ?;`, now)
}

// ###################################################
// #              Storing Tenants
// ###################################################

func (tr *TenantRepository) StoreTenant(transaction *sql.Tx, tenant *Tenant) error {
	if err := tenant.Validate(); err != nil {
		return fmt.Errorf("tenant validation failed: %w", err)
	}

	if tenant.ID == "" {
		tenant.ID = ulid.Make().String()
	}

	// Set database filename if not already set
	tenant.SetDatabaseFilename()

	tenant.CreatedAt = time.Now()

	result, err := tr.db.Insert("tenants", TenantToRowData(tenant), transaction)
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
// #              Updating Tenants
// ###################################################

func (tr *TenantRepository) UpdateTenant(transaction *sql.Tx, tenant *Tenant) error {
	if err := tenant.Validate(); err != nil {
		return fmt.Errorf("tenant validation failed: %w", err)
	}

	// Set updated timestamp
	now := time.Now()
	tenant.UpdatedAt = &now

	result, err := tr.db.Update("tenants", "id = '"+tenant.ID+"'", TenantToRowData(tenant), transaction)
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

func (tr *TenantRepository) PartialUpdateTenant(transaction *sql.Tx, tenant *Tenant, fields []string) error {
	if err := tenant.Validate(); err != nil {
		return fmt.Errorf("tenant validation failed: %w", err)
	}

	// Set updated timestamp
	now := time.Now()
	tenant.UpdatedAt = &now

	fieldMap, err := dblite.DataMapSubset(TenantToRowData(tenant), fields)
	if err != nil {
		return err
	}

	result, err := tr.db.Update("tenants", "id = '"+tenant.ID+"'", fieldMap, transaction)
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

// Convenience methods for common status updates
func (tr *TenantRepository) ActivateTenant(transaction *sql.Tx, tenantID, updatedBy string) error {
	tenant, err := tr.FindTenantByID(tenantID)
	if err != nil {
		return err
	}

	tenant.Activate()
	tenant.UpdatedBy = updatedBy

	return tr.UpdateTenant(transaction, tenant)
}

func (tr *TenantRepository) SuspendTenant(transaction *sql.Tx, tenantID, updatedBy string) error {
	tenant, err := tr.FindTenantByID(tenantID)
	if err != nil {
		return err
	}

	tenant.Suspend()
	tenant.UpdatedBy = updatedBy

	return tr.UpdateTenant(transaction, tenant)
}

func (tr *TenantRepository) CancelTenant(transaction *sql.Tx, tenantID, updatedBy string) error {
	tenant, err := tr.FindTenantByID(tenantID)
	if err != nil {
		return err
	}

	tenant.Cancel()
	tenant.UpdatedBy = updatedBy

	return tr.UpdateTenant(transaction, tenant)
}

// ###################################################
// #              Deleting Tenants
// ###################################################

func (tr *TenantRepository) DeleteTenant(tenantID, deletedBy string) error {
	now := time.Now()
	result, err := tr.db.Exec(
		"UPDATE tenants SET deleted_at = ?, deleted_by = ? WHERE id = ? AND deleted_at IS NULL;",
		now, deletedBy, tenantID,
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
// #              Destroying Tenants
// ###################################################

func (tr *TenantRepository) DestroyTenant(tenantID string) error {
	result, err := tr.db.Exec("DELETE FROM tenants WHERE id = ?;", tenantID)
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

func (tr *TenantRepository) querySingle(query string, args ...any) (*Tenant, error) {
	rows, err := tr.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tenant, err := TenantScanRow(rows)
	if err != nil {
		return nil, err
	}

	return tenant, nil
}

func (tr *TenantRepository) queryMany(query string, args ...any) ([]*Tenant, error) {
	rows, err := tr.db.Query(query, args...)
	if err != nil {
		return nil, err
	}

	var tenants []*Tenant
	for rows.Next() {
		tenant, err := TenantScanRow(rows)
		if err != nil {
			return nil, err
		}

		tenants = append(tenants, tenant)
	}

	return tenants, nil
}

// ###################################################
// #            DB Interaction Funcs
// ###################################################

func TenantToFieldMap(t *Tenant) dblite.FieldMap {
	return dblite.FieldMap{
		"id":                &t.ID,
		"name":              &t.Name,
		"slug":              &t.Slug,
		"database_filename": &t.DatabaseFilename,
		"status":            &t.Status,
		"plan_id":           &t.PlanID,
		"owner_user_id":     &t.OwnerUserID,
		"contact_email":     &t.ContactEmail,
		"contact_name":      &t.ContactName,
		"max_users":         &t.MaxUsers,
		"max_storage":       &t.MaxStorage,
		"is_active":         &t.IsActive,
		"trial_expires_at":  &t.TrialExpiresAt,
		"created_at":        &t.CreatedAt,
		"created_by":        &t.CreatedBy,
		"updated_at":        &t.UpdatedAt,
		"updated_by":        &t.UpdatedBy,
		"deleted_at":        &t.DeletedAt,
		"deleted_by":        &t.DeletedBy,
	}
}

func TenantToRowData(t *Tenant) dblite.DataMap {
	return dblite.DataMap{
		"id":                t.ID,
		"name":              t.Name,
		"slug":              t.Slug,
		"database_filename": t.DatabaseFilename,
		"status":            t.Status,
		"plan_id":           t.PlanID,
		"owner_user_id":     t.OwnerUserID,
		"contact_email":     t.ContactEmail,
		"contact_name":      t.ContactName,
		"max_users":         t.MaxUsers,
		"max_storage":       t.MaxStorage,
		"is_active":         t.IsActive,
		"trial_expires_at":  t.TrialExpiresAt,
		"created_at":        t.CreatedAt,
		"created_by":        t.CreatedBy,
		"updated_at":        t.UpdatedAt,
		"updated_by":        t.UpdatedBy,
		"deleted_at":        t.DeletedAt,
		"deleted_by":        t.DeletedBy,
	}
}

func TenantScanRow(scannable dblite.Scannable) (*Tenant, error) {
	tenant := NewEmptyTenant()

	if _, err := dblite.ScanWithMap(scannable, TenantToFieldMap(tenant)); err != nil {
		return nil, err
	}

	return tenant, nil
}
