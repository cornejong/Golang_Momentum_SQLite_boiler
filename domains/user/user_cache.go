package user

import "corne.dev/boilerplates/go_momentum/internal/locksmith"

type UserLRUCache = locksmith.LRUCache[string, *User]

var UserCache *UserLRUCache

func InitializeUserCache(capacity int) {
	UserCache = locksmith.NewLRUCache[string, *User](capacity)
}
