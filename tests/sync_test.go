package tests

import (
	"testing"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
	"webtyp.com/crud"
	"webtyp.com/dbsync"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
)

type patientsOf []string

func (p patientsOf) PatientsOf(string) ([]string, error) { return p, nil }

// syncedIDs lee con las condiciones de la regla rule para la cuenta u1 y devuelve los ids que bajarían al equipo.
func syncedIDs(t *testing.T, db *orm.DB, rule dbsync.Rule) []string {
	t.Helper()
	conds, err := rule.Scope("u1")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	err = orm.GlobalStore(db, nil).ReadAll(rule.Model, crud.Query{Conditions: conds}, func(m model.Model) {
		switch r := m.(type) {
		case *clinicalencounter.MedicalHistory:
			got = append(got, r.Id)
		case *clinicalencounter.Addendum:
			got = append(got, r.Id)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// El equipo recibe las fichas de los pacientes de la agenda de hoy y las adendas de esas fichas; sin agenda, nada (D22).
func TestSync_OnlyTodaysPatientsVisits(t *testing.T) {
	db := orm.New(mem.New())
	m, err := clinicalencounter.New(db, clinicalencounter.Deps{TenantID: "t1", Zone: clinicZone})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []model.Model{
		&clinicalencounter.MedicalHistory{Id: "v1", TenantId: "t1", PatientId: "p1", DoctorId: "d1", Status: clinicalencounter.StatusCompleted, Reason: "Control", PatientNameSnapshot: "Juan", DoctorNameSnapshot: "Dr. Rojas", UpdatedAt: 1},
		&clinicalencounter.MedicalHistory{Id: "v2", TenantId: "t1", PatientId: "p2", DoctorId: "d1", Status: clinicalencounter.StatusCompleted, Reason: "Control", PatientNameSnapshot: "Ana", DoctorNameSnapshot: "Dr. Rojas", UpdatedAt: 1},
		&clinicalencounter.Addendum{Id: "a1", TenantId: "t1", MedicalHistoryId: "v1", Text: "uno"},
		&clinicalencounter.Addendum{Id: "a2", TenantId: "t1", MedicalHistoryId: "v2", Text: "dos"},
	} {
		if err := db.Create(r); err != nil {
			t.Fatal(err)
		}
	}
	rules := clinicalencounter.SyncRules(patientsOf{"p1"}, m)
	if got := syncedIDs(t, db, rules[0]); len(got) != 1 || got[0] != "v1" {
		t.Fatalf("with p1 in today's agenda the device gets visits %v, want only v1", got)
	}
	if got := syncedIDs(t, db, rules[3]); len(got) != 1 || got[0] != "a1" {
		t.Fatalf("the device gets addenda %v, want only a1 (of v1)", got)
	}
	none := clinicalencounter.SyncRules(patientsOf{}, m)
	if got := syncedIDs(t, db, none[0]); len(got) != 0 {
		t.Fatalf("with no agenda the device gets visits %v, want none", got)
	}
	if got := syncedIDs(t, db, none[3]); len(got) != 0 {
		t.Fatalf("with no agenda the device gets addenda %v, want none", got)
	}
}
