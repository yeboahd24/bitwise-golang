package auth

const (
	PERM_CREATE_USER  = 1 << 0 // 1
	PERM_EDIT_USER    = 1 << 1 // 2
	PERM_DELETE_USER  = 1 << 2 // 4
	PERM_VIEW_REPORTS = 1 << 3 // 8
	PERM_EXPORT_DATA  = 1 << 4 // 16
	PERM_MANAGE_ROLES = 1 << 5 // 32
	PERM_SUPER_ADMIN  = 1 << 6 // 64
)

const (
	FEATURE_DARK_MODE      = 1 << 0 // 1
	FEATURE_BETA_DASHBOARD = 1 << 1 // 2
	FEATURE_NEW_SEARCH     = 1 << 2 // 4
	FEATURE_ADS_FREE       = 1 << 3 // 8
)

func HasPerm(mask, perm int64) bool {
	return mask&perm != 0
}

func HasFeature(mask, feature int64) bool {
	return mask&feature != 0
}