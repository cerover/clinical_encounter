package tests

import (
	"testing"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
	"webtyp.com/events"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
)

type mockPublisher struct{ Events []events.Event }

// events.Publisher.Publish is fire-and-forget: NO error return (verified against
// webtyp.com/events@v0.0.2 — a `Publish(e Event) error` signature does not compile).
func (p *mockPublisher) Publish(e events.Event) {
	p.Events = append(p.Events, e)
}

var _ events.Publisher = (*mockPublisher)(nil)

func setup(t *testing.T) *clinicalencounter.Module {
	t.Helper()
	db := orm.New(mem.New())
	m, err := clinicalencounter.New(db, clinicalencounter.Deps{TenantID: "t1", Zone: clinicZone})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return m
}

// clinicZone es la zona de la clínica de las pruebas: el módulo la exige (Deps.Zone).
var clinicZone = func() time.Zone {
	z, err := time.LoadZone("America/Santiago")
	if err != nil {
		panic(err)
	}
	return z
}()
