package dblite

import (
	"log/slog"
	"slices"
	"time"

	"corne.dev/boilerplates/go_momentum/internal/locksmith"
	util "corne.dev/boilerplates/go_momentum/internal/utils"
)

// ###################################################
// # TODO:
// # - Rename struct to "SQLiteDatabaseCollection"
// # - Move from MutexMap to sync.Map
// # - Remove Gorm
// # - Add Sqlite in place of gorm
// # - implement functional options pattern
// # - Research a generic way of having the database separate from the collection
// ###################################################

type SQLiteDatabaseCollection struct {
	TenantDatabaseDirectory string
	Databases               *locksmith.MutexMap[string, *Database]
	LastAccessed            *locksmith.MutexMap[string, time.Time]
	MaxInactivity           time.Duration
	quarantined             []string // Cleaned up but still in quarantine
	protected               []string // Protected from cleanup
	cleanupInterval         time.Duration
	cleanupTicker           *time.Ticker
	cleanupQuitChannel      chan struct{}
}

func NewSQLiteDatabaseCollection(databaseDirectory string, maxInactivity time.Duration, cleanupInterval time.Duration) (*SQLiteDatabaseCollection, error) {
	collection := &SQLiteDatabaseCollection{
		TenantDatabaseDirectory: databaseDirectory,
		Databases:               locksmith.NewMutexMap[string, *Database](),
		LastAccessed:            locksmith.NewMutexMap[string, time.Time](),
		MaxInactivity:           maxInactivity,
		cleanupInterval:         cleanupInterval,
		cleanupTicker:           time.NewTicker(cleanupInterval),
		cleanupQuitChannel:      make(chan struct{}),
	}

	// TODO: Make this user invokable
	// go func() {
	// 	for {
	// 		select {
	// 		case <-collection.cleanupTicker.C:
	// 			collection.UnloadInactiveDatabases()
	//
	// 		case <-collection.cleanupQuitChannel:
	// 			collection.cleanupTicker.Stop()
	// 			return
	// 		}
	// 	}
	// }()

	return collection, nil
}

// Add the context key to the config of the collection
// func (collection *TenantDatabaseCollection) GetDatabaseForTenantByContext(ctx context.Context) *gorm.DB {
// 	tenantIdentifier := ctx.Value(constants.TenantIdentifierContextKey)
// 	if tenantIdentifier == nil {
// 		return nil
// 	}
//
// 	return collection.GetDatabaseForTenant(tenantIdentifier.(string))
// }

func (collection *SQLiteDatabaseCollection) GetDatabase(identifier string) *Database {
	if slices.Contains(collection.quarantined, identifier) {
		return nil
	}

	if db, found := collection.Databases.Get(identifier); found {
		collection.LastAccessed.Set(identifier, time.Now())
		return db
	}

	return nil
}

func (collection *SQLiteDatabaseCollection) DatabaseIsLoaded(identifier string) bool {
	return collection.Databases.Exists(identifier) && !slices.Contains(collection.quarantined, identifier)
}

func (collection *SQLiteDatabaseCollection) LoadDatabase(identifier string, name, path string) error {
	// TODO: Decouple this.. No database creation in this collection
	db, err := NewDatabase(name, path)
	if err != nil {
		return err
	}

	if slices.Contains(collection.quarantined, identifier) {
		collection.quarantined = util.SliceRemoveIndex(collection.quarantined, slices.Index(collection.quarantined, identifier))
	}

	collection.Databases.Set(identifier, db)
	collection.LastAccessed.Set(identifier, time.Now())

	slog.Info("[SQLiteDatabaseCollection] Loaded database", "identifier", identifier)

	return nil
}

func (collection *SQLiteDatabaseCollection) UnLoadDatabase(identifier string) {
	if !collection.Databases.Exists(identifier) {
		slog.Error("[SQLiteDatabaseCollection][UnLoadDatabase] Trying to unload database which is not in collection", "identifier", identifier)
		return
	}

	if slices.Contains(collection.protected, identifier) {
		slog.Error("[SQLiteDatabaseCollection][UnLoadDatabase] Can not unload protected database", "identifier", identifier)
		return
	}

	collection.Databases.Delete(identifier)
	collection.LastAccessed.Delete(identifier)

	// sqlDB, err := db.DB()
	// if err != nil {
	// 	slog.Error("[TenantDatabases] Error while getting SQL DB from gorm DB", "tenant-identifier", identifier, "error", err)
	// 	return
	// }
	//
	// if err := sqlDB.Close(); err != nil {
	// 	slog.Error("[TenantDatabases] Error while closing SQL DB", "tenant-identifier", identifier, "error", err)
	// }

	slog.Info("[SQLiteDatabaseCollection][UnLoadDatabase] Unloaded database", "identifier", identifier)
}

func (collection *SQLiteDatabaseCollection) KeepDatabase(identifier string) {
	collection.LastAccessed.Set(identifier, time.Now())
}
func (collection *SQLiteDatabaseCollection) ProtectDatabase(identifier string) {
	collection.protected = append(collection.protected, identifier)
}

// TODO: Add a func to "unProtect" a database

func (collection *SQLiteDatabaseCollection) UnloadInactiveDatabases() {
	quarantined := []string{}
	for identifier, _ := range collection.Databases.Iterator() {
		if slices.Contains(collection.protected, identifier) {
			continue
		}

		lastAccessed, ok := collection.LastAccessed.Get(identifier)
		if !ok {
			slog.Info("[SQLiteDatabaseCollection] Database has no lastAccessed Time", "identifier", identifier)
			quarantined = append(quarantined, identifier)
			continue
		}

		if time.Since(lastAccessed) < collection.MaxInactivity {
			slog.Info("[SQLiteDatabaseCollection] Database last access time is longer than max inactivity", "identifier", identifier)
			quarantined = append(quarantined, identifier)
		}
	}

	for _, identifier := range collection.quarantined {
		collection.UnLoadDatabase(identifier)
		// collection.Databases.Delete(identifier)
		// collection.LastAccessed.Delete(identifier)
	}

	collection.quarantined = quarantined
}
