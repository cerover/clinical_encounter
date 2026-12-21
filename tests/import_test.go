package tests

import (
	"testing"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/time"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
)

func TestImportVisitKeepsDates(t *testing.T) {
	m := setup(t)
	attentionAt := time.Unix(1520848800) // 2018-03-12 10:00 UTC
	v := clinicalencounter.MedicalHistory{
		Id:                  "v1",
		TenantId:            "t1",
		PatientId:           "p1",
		DoctorId:            "d1",
		Reason:              "control",
		AttentionAt:         attentionAt,
		PatientNameSnapshot: "Ana",
		PatientRutSnapshot:  "1-9",
		DoctorNameSnapshot:  "Dra. Pérez",
	}

	imported, err := m.ImportVisit(v)
	if err != nil {
		t.Fatalf("ImportVisit: %v", err)
	}

	if imported.Status != clinicalencounter.StatusCompleted {
		t.Errorf("expected status %s, got %s", clinicalencounter.StatusCompleted, imported.Status)
	}

	expectedNano := time.Nano(int64(attentionAt) * 1e9)
	if imported.StartedAt != expectedNano {
		t.Errorf("expected StartedAt %v, got %v", expectedNano, imported.StartedAt)
	}
	if imported.FinishedAt != expectedNano {
		t.Errorf("expected FinishedAt %v, got %v", expectedNano, imported.FinishedAt)
	}
}

func TestImportVisitTwice(t *testing.T) {
	m := setup(t)
	v := clinicalencounter.MedicalHistory{
		Id:                  "v1",
		TenantId:            "t1",
		PatientId:           "p1",
		DoctorId:            "d1",
		Reason:              "control",
		AttentionAt:         100,
		PatientNameSnapshot: "Ana",
		PatientRutSnapshot:  "1-9",
		DoctorNameSnapshot:  "Dra. Pérez",
	}

	_, err := m.ImportVisit(v)
	if err != nil {
		t.Fatalf("first ImportVisit: %v", err)
	}

	v.Diagnostic = "new diagnostic"
	_, err = m.ImportVisit(v)
	if err != nil {
		t.Fatalf("second ImportVisit: %v", err)
	}

	list, err := m.ListVisitsByPatient("t1", "p1")
	if err != nil {
		t.Fatalf("ListVisitsByPatient: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 row, got %d", len(list))
	}
	if list[0].Diagnostic != "new diagnostic" {
		t.Errorf("expected updated diagnostic 'new diagnostic', got %q", list[0].Diagnostic)
	}
}

func TestImportVisitOtherPatient(t *testing.T) {
	m := setup(t)
	v1 := clinicalencounter.MedicalHistory{
		Id:                  "v1",
		TenantId:            "t1",
		PatientId:           "p1",
		DoctorId:            "d1",
		Reason:              "control",
		AttentionAt:         100,
		PatientNameSnapshot: "Ana",
		PatientRutSnapshot:  "1-9",
		DoctorNameSnapshot:  "Dra. Pérez",
	}
	_, err := m.ImportVisit(v1)
	if err != nil {
		t.Fatalf("first ImportVisit: %v", err)
	}

	v2 := v1
	v2.PatientId = "p2"
	_, err = m.ImportVisit(v2)
	if err == nil || err.Error() != clinicalencounter.ErrIdTaken.Error() {
		t.Fatalf("expected ErrIdTaken, got %v", err)
	}
}

func TestImportVisitNoDate(t *testing.T) {
	m := setup(t)
	v := clinicalencounter.MedicalHistory{
		Id:                  "v1",
		TenantId:            "t1",
		PatientId:           "p1",
		DoctorId:            "d1",
		Reason:              "control",
		AttentionAt:         0,
		PatientNameSnapshot: "Ana",
		PatientRutSnapshot:  "1-9",
		DoctorNameSnapshot:  "Dra. Pérez",
	}
	_, err := m.ImportVisit(v)
	if err == nil || err.Error() != clinicalencounter.ErrImportDate.Error() {
		t.Fatalf("expected ErrImportDate, got %v", err)
	}
}

func TestImportVisitMissingReason(t *testing.T) {
	m := setup(t)
	v := clinicalencounter.MedicalHistory{
		Id:                  "v1",
		TenantId:            "t1",
		PatientId:           "p1",
		DoctorId:            "d1",
		Reason:              "",
		AttentionAt:         100,
		PatientNameSnapshot: "Ana",
		PatientRutSnapshot:  "1-9",
		DoctorNameSnapshot:  "Dra. Pérez",
	}
	_, err := m.ImportVisit(v)
	if err == nil || err.Error() != clinicalencounter.ErrMissingArgs.Error() {
		t.Fatalf("expected ErrMissingArgs, got %v", err)
	}
}

func TestImportVisitNoSupplies(t *testing.T) {
	recipes := &fakeRecipes{
		items: []string{"item1"},
		qtys:  []float64{1.0},
	}
	m := setupSupplyModule(t, recipes)

	v := clinicalencounter.MedicalHistory{
		Id:                  "v1",
		TenantId:            "t1",
		PatientId:           "p1",
		DoctorId:            "d1",
		ServiceId:           "srv1",
		Reason:              "control",
		AttentionAt:         100,
		PatientNameSnapshot: "Ana",
		PatientRutSnapshot:  "1-9",
		DoctorNameSnapshot:  "Dra. Pérez",
	}
	_, err := m.ImportVisit(v)
	if err != nil {
		t.Fatalf("ImportVisit: %v", err)
	}

	lines, err := m.ListSupplyUse("t1", "v1")
	if err != nil {
		t.Fatalf("ListSupplyUse: %v", err)
	}
	if len(lines) != 0 {
		t.Fatalf("expected 0 lines, got %d", len(lines))
	}
}

func TestImportVisitNoEvent(t *testing.T) {
	pub := &mockPublisher{}
	db := orm.New(mem.New())
	m, err := clinicalencounter.New(db, clinicalencounter.Deps{TenantID: "t1", Zone: clinicZone, Publisher: pub})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	v := clinicalencounter.MedicalHistory{
		Id:                  "v1",
		TenantId:            "t1",
		PatientId:           "p1",
		DoctorId:            "d1",
		Reason:              "control",
		AttentionAt:         100,
		PatientNameSnapshot: "Ana",
		PatientRutSnapshot:  "1-9",
		DoctorNameSnapshot:  "Dra. Pérez",
	}

	_, err = m.ImportVisit(v)
	if err != nil {
		t.Fatalf("ImportVisit: %v", err)
	}

	if len(pub.Events) != 0 {
		t.Fatalf("expected 0 events, got %d", len(pub.Events))
	}
}

// A patient may have no document (patient_directory: document_type "none") or a passport or foreign id: the visit
// stores whatever the patient has as its snapshot, empty included. Before, such a patient could not be attended.
func TestVisit_PatientWithoutRUT(t *testing.T) {
	m := setup(t)
	for i, doc := range []string{"", "AB123456"} {
		id := "visit-doc-" + string(rune('a'+i))
		if _, err := m.CreateVisit(clinicalencounter.CreateVisitArgs{
			TenantId: "t1", Id: id, PatientId: "pat_1", DoctorId: "doc_1", Reason: "control", AttentionAt: 1,
			PatientNameSnapshot: "Ana", PatientRutSnapshot: doc, DoctorNameSnapshot: "Dra. Pérez",
		}); err != nil {
			t.Errorf("CreateVisit with document %q: %v", doc, err)
		}
		if _, err := m.ImportVisit(clinicalencounter.MedicalHistory{
			Id: "imp-" + id, TenantId: "t1", PatientId: "pat_1", DoctorId: "doc_1", Reason: "control",
			AttentionAt: time.Unix(1520848800), PatientNameSnapshot: "Ana", PatientRutSnapshot: doc, DoctorNameSnapshot: "Dra. Pérez",
		}); err != nil {
			t.Errorf("ImportVisit with document %q: %v", doc, err)
		}
	}
}

// importedVisit importa una ficha cerrada v1 del paciente p1 para colgarle adjuntos.
func importedVisit(t *testing.T, m *clinicalencounter.Module, id string) {
	t.Helper()
	if _, err := m.ImportVisit(clinicalencounter.MedicalHistory{Id: id, TenantId: "t1", PatientId: "p1", DoctorId: "d1",
		Reason: "panendoscopía", AttentionAt: 100, PatientNameSnapshot: "Ana", DoctorNameSnapshot: "Dr. Acero"}); err != nil {
		t.Fatalf("ImportVisit: %v", err)
	}
}

func oldPhoto(id, visit string) clinicalencounter.Attachment {
	return clinicalencounter.Attachment{Id: id, TenantId: "t1", MedicalHistoryId: visit,
		File: "patientcare/panendoscopia/" + visit + "/" + id + ".jpg", FileType: "image/jpeg", CreatedAt: 1705189100000000000}
}

func TestImportAttachmentLinksInOrder(t *testing.T) {
	m := setup(t)
	importedVisit(t, m, "v1")
	for i, id := range []string{"f1", "f2"} {
		a, err := m.ImportAttachment(oldPhoto(id, "v1"))
		if err != nil {
			t.Fatalf("ImportAttachment(%s): %v", id, err)
		}
		if a.Number != int64(i+1) {
			t.Errorf("%s: number %d, want %d", id, a.Number, i+1)
		}
		if a.File != "patientcare/panendoscopia/v1/"+id+".jpg" {
			t.Errorf("%s: el enlace debe quedar tal cual, got %q", id, a.File)
		}
	}
	v, err := m.GetVisit("t1", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if v.AttachmentCount != 2 || v.AttachmentSeq != 2 {
		t.Errorf("la ficha debe contar 2 adjuntos: count %d seq %d", v.AttachmentCount, v.AttachmentSeq)
	}
}

func TestImportAttachmentTwiceKeepsNumber(t *testing.T) {
	m := setup(t)
	importedVisit(t, m, "v1")
	if _, err := m.ImportAttachment(oldPhoto("f1", "v1")); err != nil {
		t.Fatal(err)
	}
	again, err := m.ImportAttachment(oldPhoto("f1", "v1"))
	if err != nil {
		t.Fatalf("second ImportAttachment: %v", err)
	}
	if again.Number != 1 {
		t.Errorf("repetir conserva el número: got %d", again.Number)
	}
	v, _ := m.GetVisit("t1", "v1")
	if v.AttachmentCount != 1 || v.AttachmentSeq != 1 {
		t.Errorf("repetir no suma adjuntos: count %d seq %d", v.AttachmentCount, v.AttachmentSeq)
	}
}

func TestImportAttachmentNeverMovesToAnotherVisit(t *testing.T) {
	m := setup(t)
	importedVisit(t, m, "v1")
	importedVisit(t, m, "v2")
	if _, err := m.ImportAttachment(oldPhoto("f1", "v1")); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ImportAttachment(oldPhoto("f1", "v2")); err != clinicalencounter.ErrAttachmentIdTaken {
		t.Fatalf("expected ErrAttachmentIdTaken, got %v", err)
	}
}

func TestImportAttachmentRejects(t *testing.T) {
	m := setup(t)
	importedVisit(t, m, "v1")
	noVisit := oldPhoto("f1", "v9")
	if _, err := m.ImportAttachment(noVisit); err != clinicalencounter.ErrNotFound {
		t.Errorf("ficha inexistente: expected ErrNotFound, got %v", err)
	}
	noDate := oldPhoto("f1", "v1")
	noDate.CreatedAt = 0
	if _, err := m.ImportAttachment(noDate); err != clinicalencounter.ErrImportDate {
		t.Errorf("sin fecha: expected ErrImportDate, got %v", err)
	}
	noFile := oldPhoto("f1", "v1")
	noFile.File = ""
	if _, err := m.ImportAttachment(noFile); err != clinicalencounter.ErrMissingArgs {
		t.Errorf("sin archivo: expected ErrMissingArgs, got %v", err)
	}
}
