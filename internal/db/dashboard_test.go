package db

import (
	"context"
	"path/filepath"
	"testing"
)

// Customer 4 gets a second active row (Hotspot + PPPoE).
// Old expired rows of a customer who renewed, or several expired rows of one customer, must not inflate the count.
func TestCountExpiredCustomers(t *testing.T) {
	conn, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Exec(`CREATE TABLE subscriptions (customer_id INTEGER, status TEXT);
		INSERT INTO subscriptions VALUES
		(1,'expired'),(1,'expired'),(1,'active'),
		(2,'expired'),(2,'expired'),
		(3,'expired'),
		(4,'active')`); err != nil {
		t.Fatal(err)
	}
	n, err := New(conn).CountExpiredCustomers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("expired: got %d, want 2", n)
	}
	if _, err := conn.Exec(`INSERT INTO subscriptions VALUES (4,'active')`); err != nil {
		t.Fatal(err)
	}
	n, err = New(conn).CountActiveCustomers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("active: got %d, want 2", n)
	}
}
