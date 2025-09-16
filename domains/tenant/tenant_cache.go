package tenant

import "corne.dev/boilerplates/go_momentum/internal/locksmith"

type TenantLRUCache = locksmith.LRUCache[string, *Tenant]

var TenantCache *TenantLRUCache

func InitializeTenantCache(capacity int) {
	TenantCache = locksmith.NewLRUCache[string, *Tenant](capacity)
}
