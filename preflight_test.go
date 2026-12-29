package dachfax

import "testing"

func TestValidateDACHNumber(t *testing.T) {
	cases := []struct {
		in      string
		wantOK  bool
		country string
		rule    string
	}{
		{"030 901820", true, "DE", ""},
		{"+49 89 1234567", true, "DE", ""},
		{"+43 1 531150", true, "AT", ""},
		{"+41 44 6321111", true, "CH", ""},
		{"0180 5 123456", false, "DE", "0180"},
		{"+49 900 123456", false, "DE", "0900"},
		{"+49 170 1234567", false, "DE", "017"},
		{"+43 900 123456", false, "AT", "0900"},
		{"+41 79 1234567", false, "CH", "079"},
		{"+1 855 887 7734", false, "", "non_dach"},
	}
	for _, tc := range cases {
		got := ValidateDACHNumber(tc.in)
		if got.Valid != tc.wantOK || got.Country != tc.country || got.BlockedRule != tc.rule {
			t.Fatalf("ValidateDACHNumber(%q) = %+v, want ok=%v country=%q rule=%q", tc.in, got, tc.wantOK, tc.country, tc.rule)
		}
	}
}

func TestEstimateGroup3PageBudget(t *testing.T) {
	s := EstimateGroup3PageBudget(3)
	if s.WidthPx != 1728 || s.HorizontalDPI != 204 || s.PriceEUR != 2.99 {
		t.Fatalf("unexpected spec: %+v", s)
	}
}
