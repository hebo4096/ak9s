package azure

import "testing"

func TestComparePatchVersionNumeric(t *testing.T) {
	t.Parallel()
	if comparePatchVersion("13", "100") >= 0 {
		t.Fatal("13 should sort before 100 numerically")
	}
	if comparePatchVersion("9", "10") >= 0 {
		t.Fatal("9 should sort before 10")
	}
}

func TestFullPatchVersion(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"1.37.0": "1.37.0",
		"1.37.2": "1.37.2",
		"2":      "1.37.2",
		"0":      "1.37.0",
	}
	for in, want := range cases {
		if got := fullPatchVersion("1.37", in); got != want {
			t.Fatalf("fullPatchVersion(1.37, %q) = %q, want %q", in, got, want)
		}
	}
}
