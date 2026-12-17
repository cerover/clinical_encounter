package tests

import (
	"strings"
	"testing"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
)

var opAttachment = router.Operation{Module: clinicalencounter.ModelName, Entity: "attachment", Action: model.Create}

// attach sube file como adjunto de la ficha visitID, actuando como el doctor d1, y responde el error.
func attach(t *testing.T, m *clinicalencounter.Module, visitID string, file []byte) error {
	t.Helper()
	var got clinicalencounter.Attachment
	var callErr error
	caller := crud.LoopbackActingAs(nil, "d1", m)
	caller.(router.FileSender).SendFile(opAttachment, &clinicalencounter.Attachment{MedicalHistoryId: visitID}, file, &got, func(err error) { callErr = err })
	return callErr
}

// attachments lee los adjuntos de la ficha visitID.
func attachments(m *clinicalencounter.Module, visitID string) (clinicalencounter.AttachmentList, error) {
	var rows clinicalencounter.AttachmentList
	var callErr error
	crud.LoopbackActingAs(nil, "d1", m).Call(router.Operation{Module: clinicalencounter.ModelName, Entity: "attachment", Action: model.Read},
		&crud.ReadArgs{Filter: &clinicalencounter.Attachment{MedicalHistoryId: visitID}}, &rows, func(err error) { callErr = err })
	return rows, callErr
}

// moduleWithFiles arma el módulo con la ficha abierta v1; los archivos van al almacén en memoria de TestMain.
func moduleWithFiles(t *testing.T) *clinicalencounter.Module {
	t.Helper()
	m, err := clinicalencounter.New(orm.New(mem.New()), clinicalencounter.Deps{TenantID: "t1", Zone: clinicZone, IDs: &testIDGen{}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	newVisit(t, m)
	return m
}

// Un PDF subido a una ficha abierta queda como un adjunto de esa ficha, con el tipo leído de los bytes.
func TestAttachment_AddedToAnOpenVisit(t *testing.T) {
	m := moduleWithFiles(t)
	if err := attach(t, m, "v1", []byte("%PDF-1.7 informe")); err != nil {
		t.Fatalf("attach: %v", err)
	}
	rows, err := attachments(m, "v1")
	if err != nil || len(rows) != 1 {
		t.Fatalf("la ficha debe tener 1 adjunto, got %d, %v", len(rows), err)
	}
	if rows[0].FileType != "application/pdf" || rows[0].File == "" {
		t.Errorf("el adjunto guarda su clave y el tipo leído de los bytes, got %+v", rows[0])
	}
}

// Una ficha cerrada no recibe adjuntos: lo que quedó al cerrar la atención no se toca (D15).
func TestAttachment_ClosedVisitRefusesIt(t *testing.T) {
	m := moduleWithFiles(t)
	var closeErr error
	crud.LoopbackActingAs(nil, "d1", m).Call(router.Operation{Module: clinicalencounter.ModelName, Entity: "medical_history", Action: model.Update},
		&crud.UpdateArgs{IDs: []string{"v1"}, Fields: []string{"status"}, Record: &clinicalencounter.MedicalHistory{Status: clinicalencounter.StatusCompleted}},
		nil, func(err error) { closeErr = err })
	if closeErr != nil {
		t.Fatalf("cerrar la ficha: %v", closeErr)
	}
	if err := attach(t, m, "v1", []byte("%PDF-1.7 tarde")); err == nil || !strings.Contains(err.Error(), clinicalencounter.ErrVisitClosed.Error()) {
		t.Fatalf("una ficha cerrada debe rechazar el adjunto con ErrVisitClosed, got %v", err)
	}
}

// Un tipo que el campo no acepta (SVG ejecuta JavaScript) no se guarda.
func TestAttachment_RefusedTypeIsNotStored(t *testing.T) {
	m := moduleWithFiles(t)
	if err := attach(t, m, "v1", []byte("<svg xmlns='http://www.w3.org/2000/svg'></svg>")); err == nil {
		t.Fatal("un SVG debe rechazarse")
	}
	if rows, _ := attachments(m, "v1"); len(rows) != 0 {
		t.Errorf("un archivo rechazado no deja fila, got %d", len(rows))
	}
}

// Los adjuntos se leen siempre de una ficha: sin ficha no hay lista (nunca todos).
func TestAttachment_ListNeedsAVisit(t *testing.T) {
	m := moduleWithFiles(t)
	if _, err := attachments(m, ""); err == nil || !strings.Contains(err.Error(), clinicalencounter.ErrNeedsVisit.Error()) {
		t.Fatalf("leer sin ficha debe responder ErrNeedsVisit, got %v", err)
	}
}

// removeAttachment quita el adjunto id (la ✕), actuando como el doctor d1, y responde el error.
func removeAttachment(m *clinicalencounter.Module, id string) error {
	var callErr error
	crud.LoopbackActingAs(nil, "d1", m).Call(router.Operation{Module: clinicalencounter.ModelName, Entity: "attachment", Action: model.Delete},
		&crud.DeleteArgs{IDs: []string{id}}, nil, func(err error) { callErr = err })
	return callErr
}

// closeVisit cierra la ficha v1 (la atención terminó).
func closeVisit(t *testing.T, m *clinicalencounter.Module) {
	t.Helper()
	var closeErr error
	crud.LoopbackActingAs(nil, "d1", m).Call(router.Operation{Module: clinicalencounter.ModelName, Entity: "medical_history", Action: model.Update},
		&crud.UpdateArgs{IDs: []string{"v1"}, Fields: []string{"status"}, Record: &clinicalencounter.MedicalHistory{Status: clinicalencounter.StatusCompleted}},
		nil, func(err error) { closeErr = err })
	if closeErr != nil {
		t.Fatalf("cerrar la ficha: %v", closeErr)
	}
}

// Mientras la ficha está abierta, la ✕ quita el adjunto (D7).
func TestAttachment_RemovedWhileTheVisitIsOpen(t *testing.T) {
	m := moduleWithFiles(t)
	if err := attach(t, m, "v1", []byte("%PDF-1.7 equivocado")); err != nil {
		t.Fatalf("attach: %v", err)
	}
	rows, _ := attachments(m, "v1")
	if len(rows) != 1 {
		t.Fatalf("la ficha debe tener 1 adjunto, got %d", len(rows))
	}
	if err := removeAttachment(m, rows[0].Id); err != nil {
		t.Fatalf("quitar el adjunto de una ficha abierta: %v", err)
	}
	if rows, _ := attachments(m, "v1"); len(rows) != 0 {
		t.Errorf("la ✕ debe quitar el adjunto, quedan %d", len(rows))
	}
}

// Cerrada la atención, el adjunto queda: la ✕ responde ErrVisitClosed (D15).
func TestAttachment_ClosedVisitKeepsIt(t *testing.T) {
	m := moduleWithFiles(t)
	if err := attach(t, m, "v1", []byte("%PDF-1.7 entregado")); err != nil {
		t.Fatalf("attach: %v", err)
	}
	rows, _ := attachments(m, "v1")
	closeVisit(t, m)
	if err := removeAttachment(m, rows[0].Id); err == nil || !strings.Contains(err.Error(), clinicalencounter.ErrVisitClosed.Error()) {
		t.Fatalf("una ficha cerrada debe conservar el adjunto con ErrVisitClosed, got %v", err)
	}
	if rows, _ := attachments(m, "v1"); len(rows) != 1 {
		t.Errorf("el adjunto debe seguir, got %d", len(rows))
	}
}

// Cada adjunto se llama por su número en la ficha (1, 2, 3…, D33): el siguiente al último dado, aunque se quite uno,
// así «adjunto 3» sigue siendo el mismo para quien lo vio; y la ficha cuenta los que tiene, para el clip de la lista
// (D14).
func TestAttachment_NumberedInItsVisitAndCounted(t *testing.T) {
	m := moduleWithFiles(t)
	for i := 0; i < 3; i++ {
		if err := attach(t, m, "v1", []byte("%PDF-1.7 hoja")); err != nil {
			t.Fatalf("attach: %v", err)
		}
	}
	rows, _ := attachments(m, "v1")
	var second string
	for _, r := range rows {
		if r.Number == 2 {
			second = r.Id
		}
	}
	if second == "" {
		t.Fatalf("los adjuntos van numerados 1, 2, 3, got %+v", rows)
	}
	if err := removeAttachment(m, second); err != nil {
		t.Fatalf("quitar el adjunto 2: %v", err)
	}
	if err := attach(t, m, "v1", []byte("%PDF-1.7 otra")); err != nil {
		t.Fatalf("attach: %v", err)
	}
	rows, _ = attachments(m, "v1")
	var numbers []int64
	for _, r := range rows {
		numbers = append(numbers, r.Number)
	}
	if len(numbers) != 3 || numbers[0]+numbers[1]+numbers[2] != 1+3+4 {
		t.Errorf("el número del quitado no se vuelve a dar: want 1, 3, 4, got %v", numbers)
	}
	visit, err := m.GetVisit("t1", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if visit.AttachmentCount != 3 || visit.Item().Files != "3" {
		t.Errorf("la ficha cuenta sus adjuntos (3) y la lista lo muestra, got %d / %q", visit.AttachmentCount, visit.Item().Files)
	}
}
