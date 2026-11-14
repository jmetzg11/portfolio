package news

import "testing"

func TestPage(t *testing.T) {
	items := make([]Item, 7)

	tests := []struct {
		name     string
		cursor   int
		wantLen  int
		wantNext int
	}{
		{"first page", 0, 3, 3},
		{"middle page", 3, 3, 6},
		{"last partial page", 6, 1, 0},
		{"cursor past end", 9999, 0, 0},
		{"negative cursor", -1, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, next := Page(items, tt.cursor, 3)
			if len(page) != tt.wantLen {
				t.Errorf("len = %d, want %d", len(page), tt.wantLen)
			}
			if next != tt.wantNext {
				t.Errorf("next = %d, want %d", next, tt.wantNext)
			}
		})
	}
}
