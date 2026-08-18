package lease

import (
	"task100-leasetoken/internal/model"
)

func TestRecoverRecordsRestartAuditWhenNothingExpires(t *testing.T) {
	m, _ := newManager(t)
	if expired, err := m.Recover(); err != nil {
		t.Fatal(err)
	} else if expired != 0 {
		t.Fatalf("expired = %d, want 0", expired)
	}
	entries, err := m.ListAudit(model.ListAuditFilter{Action: model.AuditRecover, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("recovery audit entries = %d, want 1", len(entries))
	}
}
