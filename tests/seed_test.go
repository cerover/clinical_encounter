package tests

import (
	"testing"
	"webtyp.com/time"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
	ceseed "github.com/veltylabs/clinical_encounter/seed"
	"webtyp.com/crud"
	"webtyp.com/events/inprocess"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
	"webtyp.com/view"
)

func TestSeedLoad(t *testing.T) {
	db := orm.New(mem.New())
	broker := &inprocess.Broker{}

	m, err := clinicalencounter.New(db, clinicalencounter.Deps{TenantID: "t1", Zone: clinicZone, Publisher: broker})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	opt := ceseed.LoadOptions{
		Patients: []ceseed.PatientSeed{
			{ID: "p1", Name: "Patient One", DocumentNumber: "11111111-1"},
			{ID: "p2", Name: "Patient Two", DocumentNumber: "22222222-2"},
		},
		Doctors: []ceseed.DoctorSeed{
			{ID: "s1", Name: "Doctor One", Specialty: "Medicina General"},
		},
	}

	data, err := ceseed.Load(m, "t1", opt)
	if err != nil {
		t.Fatalf("seed.Load: %v", err)
	}

	if len(data.Visits) != 2 {
		t.Errorf("expected 2 visits sembradas, got %d", len(data.Visits))
	}

	// Las fichas de demo son de hace ~30 días: AttentionAt va en nanosegundos,
	// así que debe quedar al menos 29 días antes de ahora (no "hoy").
	limit := time.Unix(int64(time.NowUnix()) - 29*86400)
	for _, v := range data.Visits {
		if v.AttentionAt > limit {
			t.Errorf("visit %s: AttentionAt %d no está ~30 días atrás (límite %d)", v.Id, v.AttentionAt, limit)
		}
	}
}

func TestSeedLoadTwice(t *testing.T) {
	db := orm.New(mem.New())
	m, _ := clinicalencounter.New(db, clinicalencounter.Deps{TenantID: "t1", Zone: clinicZone})
	opt := ceseed.LoadOptions{
		Patients: []ceseed.PatientSeed{
			{ID: "p1", Name: "Patient One", DocumentNumber: "11111111-1"},
			{ID: "p2", Name: "Patient Two", DocumentNumber: "22222222-2"},
		},
		Doctors: []ceseed.DoctorSeed{
			{ID: "s1", Name: "Doctor One", Specialty: "Medicina General"},
		},
	}
	data1, err := ceseed.Load(m, "t1", opt)
	if err != nil {
		t.Fatalf("first seed.Load: %v", err)
	}
	data2, err := ceseed.Load(m, "t1", opt)
	if err != nil {
		t.Fatalf("second seed.Load: %v", err)
	}

	if len(data1.Visits) != len(data2.Visits) {
		t.Fatalf("expected same number of visits, got %d and %d", len(data1.Visits), len(data2.Visits))
	}
}

// demoRead lee, como el usuario de la demo y por la operación de la pantalla, las filas de entity que cumplen filter.
func demoRead(t *testing.T, d view.Demo, entity string, filter model.Model, into model.Decodable) {
	t.Helper()
	var callErr error
	crud.LoopbackActingAs(nil, d.Cases[0].ActingAs, d.Modules...).Call(
		router.Operation{Module: clinicalencounter.ModelName, Entity: entity, Action: model.Read},
		&crud.ReadArgs{Filter: filter}, into, func(err error) { callErr = err })
	if callErr != nil {
		t.Fatalf("leer %s como en pantalla: %v", entity, callErr)
	}
}

// La demo trae un caso por estado y cada uno se lee por la misma operación (y validación) que la pantalla: Juan con
// ficha y dos adjuntos, Pedro con ficha sin adjuntos, Ana sin fichas.
func TestSeed_DemoHasOneCasePerStateReadableFromTheScreen(t *testing.T) {
	d, err := ceseed.Demo()
	if err != nil {
		t.Fatalf("Demo: %v", err)
	}
	for _, c := range []struct {
		patient string
		records int
	}{{"pat1", 4}, {"pat3", 1}, {"pat4", 0}} {
		var rows clinicalencounter.MedicalHistoryList
		demoRead(t, d, clinicalencounter.MedicalHistoryModel.Name, &clinicalencounter.MedicalHistory{PatientId: c.patient}, &rows)
		if len(rows) != c.records {
			t.Errorf("%s: want %d fichas, got %d", c.patient, c.records, len(rows))
		}
	}
	for _, c := range []struct {
		visit       string
		attachments int
	}{{"visit1", 2}, {"visit3", 0}} {
		var rows clinicalencounter.AttachmentList
		demoRead(t, d, clinicalencounter.AttachmentModel.Name, &clinicalencounter.Attachment{MedicalHistoryId: c.visit}, &rows)
		if len(rows) != c.attachments {
			t.Errorf("%s: want %d adjuntos, got %d", c.visit, c.attachments, len(rows))
		}
	}
}
