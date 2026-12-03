package main

import "testing"

func TestValidateTask(t *testing.T) {
	// Defines multiple validation test cases.
	testCases := []struct {
		name        string
		title       string
		expectError bool
	}{
		{
			name:        "Valid title",
			title:       "Learn Go",
			expectError: false,
		},
		{
			name:        "Empty title",
			title:       "",
			expectError: true,
		},
		{
			name:        "Whitespace-only title",
			title:       "   ",
			expectError: true,
		},
	}

	// Runs each test case.
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			task := Task{
				Title: tc.title,
			}

			err := validateTask(task)

			// Checks whether the actual result matches the expected result.
			if (err != nil) != tc.expectError {
				t.Errorf("Expected error: %v, got error: %v",
					tc.expectError, err)
			}
		})
	}
}
