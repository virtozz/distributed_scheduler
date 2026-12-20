package domain

import "testing"

func TestStatusValid(t *testing.T) {
	testcases := []struct {
		name     string
		status   Status
		expected bool
	}{
		{name: "should return true if status pending", status: "pending", expected: true},
		{name: "should return true if status running", status: "running", expected: true},
		{name: "should return true if status completed", status: "completed", expected: true},
		{name: "should return true if status failed", status: "failed", expected: true},
		{name: "should return true if status dead", status: "dead", expected: true},
		{name: "should return false if status empty string", status: "", expected: false},
		{name: "should return false if status cancelled", status: "cancelled", expected: false},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.status.Valid() != tc.expected {
				t.Errorf("want %v, got %v", tc.expected, tc.status.Valid())
			}
		})
	}
}
