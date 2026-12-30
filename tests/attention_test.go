package tests

import (
	"reflect"
	"testing"

	clinicalencounter "github.com/cerover/clinical_encounter"
	"webtyp.com/crud"
	"webtyp.com/model"
)

// attend avisa un paso de la atención como el usuario del profesional.
func attend(m *clinicalencounter.Module, user, id, step string) error {
	var callErr error
	crud.LoopbackActingAs(nil, user, m).Call(op("attention", model.Create),
		&crud.CreateArgs{Records: []model.Model{&clinicalencounter.Attention{Id: id, ReservationId: "res-1", Step: step}}}, nil,
		func(err error) { callErr = err })
	return callErr
}

// Salir de un paciente cuenta como atendido solo si quedó una ficha de su reserva.
func TestAttention_LeaveIsAttendedOnlyWithAVisit(t *testing.T) {
	m, agenda := newAgendaModule(t, nil)
	for _, step := range []struct{ id, step string }{{"a1", clinicalencounter.StepStart}, {"a2", clinicalencounter.StepLeave}} {
		if err := attend(m, "user-doc-1", step.id, step.step); err != nil {
			t.Fatalf("%s: %v", step.step, err)
		}
	}
	if _, err := m.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: "t1", Id: "v1", PatientId: "pat-1", DoctorId: "staff-1", Reason: "control", ReservationId: "res-1",
		PatientNameSnapshot: "Juan Pérez", DoctorNameSnapshot: "Dra. Soto",
	}); err != nil {
		t.Fatalf("CreateVisit: %v", err)
	}
	if err := attend(m, "user-doc-1", "a3", clinicalencounter.StepLeave); err != nil {
		t.Fatalf("leave: %v", err)
	}
	want := []string{"start res-1 staff-1", "leave res-1 false", "leave res-1 true"}
	if !reflect.DeepEqual(agenda.care, want) {
		t.Fatalf("care = %v, want %v", agenda.care, want)
	}
}

func TestAttention_UnknownStepIsRejected(t *testing.T) {
	m, agenda := newAgendaModule(t, nil)
	if err := attend(m, "user-doc-1", "a1", "OTHER"); err == nil {
		t.Fatal("an unknown step was accepted")
	}
	if len(agenda.care) != 0 {
		t.Fatalf("care = %v, want none", agenda.care)
	}
}
