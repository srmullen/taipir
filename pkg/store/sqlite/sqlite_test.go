package sqlite_test

import (
	"testing"

	"srmullen/taipir/pkg/store"
	"srmullen/taipir/pkg/store/sqlite"
	"srmullen/taipir/pkg/store/storetest"
)

func TestSQLiteContract(t *testing.T) {
	storetest.ContractTests(t, func(t *testing.T) store.Store {
		s, err := sqlite.Open(":memory:")
		if err != nil {
			t.Fatalf("opening in-memory db: %v", err)
		}
		return s
	})
}
