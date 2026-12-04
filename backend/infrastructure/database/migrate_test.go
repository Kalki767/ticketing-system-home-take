package database

import "testing"

func TestDriverURL(t *testing.T) {
	cases := map[string]string{
		"postgres://u:p@h:5432/db?sslmode=disable": "pgx5://u:p@h:5432/db?sslmode=disable",
		"postgresql://u:p@h/db":                    "pgx5://u:p@h/db",
		"pgx5://u:p@h/db":                          "pgx5://u:p@h/db",
	}
	for in, want := range cases {
		if got := driverURL(in); got != want {
			t.Errorf("driverURL(%q) = %q, want %q", in, got, want)
		}
	}
}
