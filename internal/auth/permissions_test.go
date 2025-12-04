package auth

import "testing"

func TestHasPerm(t *testing.T) {
	tests := []struct {
		name     string
		mask     int64
		perm     int64
		expected bool
	}{
		{"Has CREATE_USER permission", 1, PERM_CREATE_USER, true},
		{"Has EDIT_USER permission", 3, PERM_EDIT_USER, true},
		{"Does not have DELETE_USER permission", 3, PERM_DELETE_USER, false},
		{"Has multiple permissions", 15, PERM_VIEW_REPORTS, true},
		{"Admin has all permissions", 127, PERM_SUPER_ADMIN, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HasPerm(tt.mask, tt.perm)
			if result != tt.expected {
				t.Errorf("HasPerm(%d, %d) = %v, want %v", tt.mask, tt.perm, result, tt.expected)
			}
		})
	}
}

func TestHasFeature(t *testing.T) {
	tests := []struct {
		name     string
		mask     int64
		feature  int64
		expected bool
	}{
		{"Has DARK_MODE feature", 1, FEATURE_DARK_MODE, true},
		{"Has BETA_DASHBOARD feature", 3, FEATURE_BETA_DASHBOARD, true},
		{"Does not have NEW_SEARCH feature", 3, FEATURE_NEW_SEARCH, false},
		{"Has ADS_FREE feature", 8, FEATURE_ADS_FREE, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HasFeature(tt.mask, tt.feature)
			if result != tt.expected {
				t.Errorf("HasFeature(%d, %d) = %v, want %v", tt.mask, tt.feature, result, tt.expected)
			}
		})
	}
}