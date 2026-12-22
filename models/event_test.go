package models

import (
	"math"
	"strings"
	"testing"
)

func intPtr(v int) *int           { return &v }
func floatPtr(v float64) *float64 { return &v }

func TestEventRequestValidate_Valid(t *testing.T) {
	req := EventRequest{
		Title:       "  AI Technology Conference  ",
		Description: "  A conference about AI  ",
		Location:    "  Hyderabad ",
		EventDate:   "2027-01-15T10:00:00Z",
		Category:    "Technology",
		Capacity:    intPtr(200),
		Price:       floatPtr(499.999),
	}

	got, err := req.Validate()
	if err != nil {
		t.Fatalf("expected valid request, got error: %v", err)
	}

	if got.Title != "AI Technology Conference" {
		t.Errorf("Title = %q, want trimmed title", got.Title)
	}
	if got.Location != "Hyderabad" {
		t.Errorf("Location = %q, want trimmed location", got.Location)
	}
	if got.Capacity != 200 {
		t.Errorf("Capacity = %d, want 200", got.Capacity)
	}
	if got.Price != 500.00 {
		t.Errorf("Price = %v, want 500.00", got.Price)
	}
}

func TestEventRequestValidate_DefaultFreePrice(t *testing.T) {
	req := EventRequest{
		Title:     "Free Meetup",
		Location:  "Bengaluru",
		EventDate: "2027-04-01T14:00:00Z",
		Category:  "Community",
		Capacity:  intPtr(50),
	}

	got, err := req.Validate()
	if err != nil {
		t.Fatalf("expected valid request with omitted price, got: %v", err)
	}
	if got.Price != 0 {
		t.Errorf("Price = %v, want 0", got.Price)
	}
}

func TestEventRequestValidate_InvalidCases(t *testing.T) {
	cases := []struct {
		name    string
		req     EventRequest
		wantErr string
	}{
		{
			name:    "missing title",
			req:     EventRequest{Location: "Hyderabad", EventDate: "2027-01-15T10:00:00Z", Category: "Tech", Capacity: intPtr(10)},
			wantErr: "title is required",
		},
		{
			name:    "missing location",
			req:     EventRequest{Title: "Event", EventDate: "2027-01-15T10:00:00Z", Category: "Tech", Capacity: intPtr(10)},
			wantErr: "location is required",
		},
		{
			name:    "missing date",
			req:     EventRequest{Title: "Event", Location: "Hyderabad", Category: "Tech", Capacity: intPtr(10)},
			wantErr: "event_date is required",
		},
		{
			name:    "invalid date",
			req:     EventRequest{Title: "Event", Location: "Hyderabad", EventDate: "15-01-2027", Category: "Tech", Capacity: intPtr(10)},
			wantErr: "invalid event_date format",
		},
		{
			name:    "missing category",
			req:     EventRequest{Title: "Event", Location: "Hyderabad", EventDate: "2027-01-15T10:00:00Z", Capacity: intPtr(10)},
			wantErr: "category is required",
		},
		{
			name:    "missing capacity",
			req:     EventRequest{Title: "Event", Location: "Hyderabad", EventDate: "2027-01-15T10:00:00Z", Category: "Tech"},
			wantErr: "capacity is required",
		},
		{
			name:    "zero capacity",
			req:     EventRequest{Title: "Event", Location: "Hyderabad", EventDate: "2027-01-15T10:00:00Z", Category: "Tech", Capacity: intPtr(0)},
			wantErr: "capacity must be greater than zero",
		},
		{
			name:    "negative capacity",
			req:     EventRequest{Title: "Event", Location: "Hyderabad", EventDate: "2027-01-15T10:00:00Z", Category: "Tech", Capacity: intPtr(-5)},
			wantErr: "capacity must be greater than zero",
		},
		{
			name:    "negative price",
			req:     EventRequest{Title: "Event", Location: "Hyderabad", EventDate: "2027-01-15T10:00:00Z", Category: "Tech", Capacity: intPtr(10), Price: floatPtr(-1)},
			wantErr: "price must not be negative",
		},
		{
			name:    "NaN price",
			req:     EventRequest{Title: "Event", Location: "Hyderabad", EventDate: "2027-01-15T10:00:00Z", Category: "Tech", Capacity: intPtr(10), Price: floatPtr(math.NaN())},
			wantErr: "price must be a valid number",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.req.Validate()
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErr)
			}
		})
	}
}

