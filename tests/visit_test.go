package tests

import (
	"testing"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
)

func TestCreateVisit_HappyPath(t *testing.T) {
	m := setup(t)
	rec, err := m.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: "t1", Id: "visit_123",
		PatientId:           "pat_1",
		DoctorId:            "doc_1",
		Reason:              "Control rutinario",
		AttentionAt:         1700000000,
		PatientNameSnapshot: "Juan Pérez",
		PatientRutSnapshot:  "1-9",
		DoctorNameSnapshot:  "Dr. Soto",
	})
	if err != nil {
		t.Fatalf("CreateVisit: %v", err)
	}
	if rec.Id == "" {
		t.Fatal("expected a non-empty Id")
	}
	if rec.Status != clinicalencounter.StatusCreated {
		t.Fatalf("expected Status %q, got %q", clinicalencounter.StatusCreated, rec.Status)
	}
}

// TestCreateVisit_DefaultsAttentionAtToNow: attention_at is model.Int() in
// MedicalHistoryModel (not an input.* widget — see model.go's own field
// comment), so webtyp/form never renders it and every crudview-driven "new
// ficha" submission reaches here with AttentionAt == 0. Rejecting that as
// ErrMissingArgs (the pre-fix behavior) made the generic "+" create flow
// permanently fail in production — a clinical encounter is created because
// it is happening now, so a zero AttentionAt must default to time.Now(),
// not error.
func TestCreateVisit_DefaultsAttentionAtToNow(t *testing.T) {
	m := setup(t)
	rec, err := m.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: "t1", Id: "visit_123",
		PatientId:           "pat_1",
		DoctorId:            "doc_1",
		Reason:              "Control rutinario",
		PatientNameSnapshot: "Juan Pérez",
		PatientRutSnapshot:  "1-9",
		DoctorNameSnapshot:  "Dr. Soto",
	})
	if err != nil {
		t.Fatalf("CreateVisit: %v", err)
	}
	if rec.AttentionAt <= 0 {
		t.Fatalf("expected AttentionAt to default to now, got %d", rec.AttentionAt)
	}
}

func TestCreateVisit_MissingRequiredArgs(t *testing.T) {
	m := setup(t)
	_, err := m.CreateVisit(clinicalencounter.CreateVisitArgs{})
	if err == nil || err.Error() != clinicalencounter.ErrTenantRequired.Error() {
		t.Fatalf("expected ErrTenantRequired, got %v", err)
	}
}

func TestGetVisit_NotFound(t *testing.T) {
	m := setup(t)
	_, err := m.GetVisit("t1", "does-not-exist")
	if err == nil || err.Error() != clinicalencounter.ErrNotFound.Error() {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestListVisitsByPatient(t *testing.T) {
	m := setup(t)
	_, err := m.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: "t1", Id: "visit_1",
		PatientId: "pat_1", DoctorId: "doc_1", Reason: "r", AttentionAt: 1,
		PatientNameSnapshot: "P", PatientRutSnapshot: "1-9", DoctorNameSnapshot: "D",
	})
	if err != nil {
		t.Fatalf("CreateVisit: %v", err)
	}
	list, err := m.ListVisitsByPatient("t1", "pat_1")
	if err != nil {
		t.Fatalf("ListVisitsByPatient: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 record, got %d", len(list))
	}
}

func TestCreateVisit_RetryIdempotency(t *testing.T) {
	db := orm.New(mem.New())
	pub := &mockPublisher{}
	m, err := clinicalencounter.New(db, clinicalencounter.Deps{TenantID: "t1", Zone: clinicZone, Publisher: pub})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	args := clinicalencounter.CreateVisitArgs{
		TenantId: "t1", Id: "visit_1",
		PatientId:           "pat_1",
		DoctorId:            "doc_1",
		Reason:              "Initial",
		PatientNameSnapshot: "P", PatientRutSnapshot: "1-9", DoctorNameSnapshot: "D",
	}

	rec1, err := m.CreateVisit(args)
	if err != nil {
		t.Fatalf("first CreateVisit: %v", err)
	}

	rec2, err := m.CreateVisit(args)
	if err != nil {
		t.Fatalf("second CreateVisit: %v", err)
	}

	if rec1.Id != rec2.Id {
		t.Fatalf("expected second CreateVisit to return the same visit id, got %q and %q", rec1.Id, rec2.Id)
	}

	if len(pub.Events) != 1 {
		t.Fatalf("expected 1 published event, got %d", len(pub.Events))
	}
}

func TestCreateVisit_RetryCollision(t *testing.T) {
	m := setup(t)
	_, err := m.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: "t1", Id: "visit_1",
		PatientId:           "pat_1",
		DoctorId:            "doc_1",
		Reason:              "Initial",
		PatientNameSnapshot: "P", PatientRutSnapshot: "1-9", DoctorNameSnapshot: "D",
	})
	if err != nil {
		t.Fatalf("first CreateVisit: %v", err)
	}

	_, err = m.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: "t1", Id: "visit_1",
		PatientId:           "pat_2",
		DoctorId:            "doc_1",
		Reason:              "Initial",
		PatientNameSnapshot: "P2", PatientRutSnapshot: "2-9", DoctorNameSnapshot: "D",
	})
	if err == nil || err.Error() != clinicalencounter.ErrIdTaken.Error() {
		t.Fatalf("expected ErrIdTaken, got %v", err)
	}
}

func TestCreateVisit_MissingArgs(t *testing.T) {
	m := setup(t)
	_, err := m.CreateVisit(clinicalencounter.CreateVisitArgs{TenantId: "t1"})
	if err == nil || err.Error() != clinicalencounter.ErrMissingArgs.Error() {
		t.Fatalf("expected ErrMissingArgs, got %v", err)
	}
}

func TestGetVisit_TenantIsolation(t *testing.T) {
	m := setup(t)
	_, err := m.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: "t1", Id: "visit_1", PatientId: "pat_1", DoctorId: "doc_1",
		Reason: "Control", AttentionAt: 1, PatientNameSnapshot: "P",
		PatientRutSnapshot: "1-9", DoctorNameSnapshot: "D",
	})
	if err != nil {
		t.Fatalf("CreateVisit: %v", err)
	}

	_, err = m.GetVisit("t2", "visit_1")
	if err == nil || err.Error() != clinicalencounter.ErrNotFound.Error() {
		t.Fatalf("expected ErrNotFound for different tenant, got %v", err)
	}
}
