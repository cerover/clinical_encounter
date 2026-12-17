package tests

import (
	"strings"
	"testing"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
	"webtyp.com/crud"
	"webtyp.com/model"
)

func addAddendum(m *clinicalencounter.Module, visitID, text string) error {
	row := &clinicalencounter.Addendum{MedicalHistoryId: visitID, Text: text}
	return call(m, op("addendum", model.Create), &crud.CreateArgs{Records: []model.Model{row}}, nil)
}

// Una adenda es para una ficha completada: abierta, lo que falta se escribe en la ficha (D28).
func TestAddendum_OnlyOnACompletedVisit(t *testing.T) {
	m := moduleWithFiles(t)
	if err := addAddendum(m, "v1", "tarde"); err == nil || !strings.Contains(err.Error(), clinicalencounter.ErrVisitStillOpen.Error()) {
		t.Fatalf("an open visit must refuse an addendum with ErrVisitStillOpen, got %v", err)
	}
	closeVisit(t, m)
	if err := addAddendum(m, "v1", "Resultado de la biopsia: negativo"); err != nil {
		t.Fatalf("a completed visit takes an addendum: %v", err)
	}
	var rows clinicalencounter.AddendumList
	if err := call(m, op("addendum", model.Read), &crud.ReadArgs{Filter: &clinicalencounter.Addendum{MedicalHistoryId: "v1"}}, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Text != "Resultado de la biopsia: negativo" || rows[0].AuthorId == "" || rows[0].CreatedAt == 0 {
		t.Fatalf("the addendum keeps its text, author and time, got %+v", rows)
	}
}

// Solo el profesional de la ficha le agrega una adenda.
func TestAddendum_OnlyTheVisitsProfessional(t *testing.T) {
	m := moduleWithFiles(t)
	closeVisit(t, m)
	var callErr error
	row := &clinicalencounter.Addendum{MedicalHistoryId: "v1", Text: "ajeno"}
	crud.LoopbackActingAs(nil, "d2", m).Call(op("addendum", model.Create), &crud.CreateArgs{Records: []model.Model{row}}, nil,
		func(err error) { callErr = err })
	if callErr == nil || !strings.Contains(callErr.Error(), clinicalencounter.ErrNotVisitDoctor.Error()) {
		t.Fatalf("another professional must be refused with ErrNotVisitDoctor, got %v", callErr)
	}
}

// Un cambio que llega para una ficha ya cerrada (escrito sin conexión) pide una adenda (D28).
func TestVisit_ChangeAfterClosingAsksForAnAddendum(t *testing.T) {
	m := moduleWithFiles(t)
	closeVisit(t, m)
	err := call(m, op("medical_history", model.Update),
		&crud.UpdateArgs{IDs: []string{"v1"}, Fields: []string{"diagnostic"}, Record: &clinicalencounter.MedicalHistory{Diagnostic: "tarde"}}, nil)
	if err == nil || !strings.Contains(err.Error(), clinicalencounter.ErrVisitClosedAddAddendum.Error()) {
		t.Fatalf("a closed visit must answer ErrVisitClosedAddAddendum, got %v", err)
	}
}

// Las adendas se ven bajo la ficha solo cuando está completada (D28).
func TestAddendum_ShownOnlyUnderACompletedVisit(t *testing.T) {
	child := model.Child{Definition: &clinicalencounter.AddendumModel}
	if (&clinicalencounter.MedicalHistory{Status: clinicalencounter.StatusInProgress}).ShowsChild(child) {
		t.Fatal("an open visit must not show addenda")
	}
	if !(&clinicalencounter.MedicalHistory{Status: clinicalencounter.StatusCompleted}).ShowsChild(child) {
		t.Fatal("a completed visit must show its addenda")
	}
}

// La ficha, el informe y las adendas guardan sus versiones 15 años (D24, ley 20.584).
func TestClinicalRecord_KeepsVersionsFifteenYears(t *testing.T) {
	for _, v := range []model.Versioned{&clinicalencounter.MedicalHistory{}, &clinicalencounter.EndoscopyReport{}, &clinicalencounter.Addendum{}} {
		if v.KeepVersions() != model.Years(15) {
			t.Fatalf("%T keeps versions %d days, want 15 years", v, v.KeepVersions())
		}
	}
}
