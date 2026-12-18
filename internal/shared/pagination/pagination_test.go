package pagination

import (
	"testing"

	"github.com/yekern/axon/database"
)

func TestNormalize(t *testing.T) {
	cases := []struct {
		in         database.Query
		page, size int
	}{
		{database.Query{}, 1, database.DefaultPageSize},
		{database.Query{Page: 2, PageSize: 50}, 2, 50},
		{database.Query{Page: -1, PageSize: 1000}, 1, database.MaxPageSize},
		{database.Query{Page: 1, PageSize: -5}, 1, database.DefaultPageSize},
	}
	for _, c := range cases {
		page, size := Normalize(c.in)
		if page != c.page || size != c.size {
			t.Fatalf("Normalize(%+v) = %d,%d want %d,%d", c.in, page, size, c.page, c.size)
		}
	}
}
