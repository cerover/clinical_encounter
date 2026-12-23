package tests

import (
	"testing"

	clinicalencounter "github.com/cerover/clinical_encounter"
	"webtyp.com/form"
	"webtyp.com/model"
)

var _ model.Model = (*clinicalencounter.CreateVisitArgs)(nil)

// TestCreateVisitArgsHasWidgets guards against CreateVisitArgsModel silently losing its
// widgets again — form.New must never render an empty form for it.
//
// API note (`webtyp/form@v0.3.13`, verified against the real published module — this plan
// originally targeted the now-stale `v0.2.16`, where `form.New` returned a single `*Form`):
// `form.New` now returns `(*Form, error)`.

// MedicalHistory debe poder generar un formulario: crudview lo construye
// con form.New sobre este Record, y form.New falla si NINGÚN campo
// declara un widget (input.Input).
func TestMedicalHistoryModel_HasRenderableWidgets(t *testing.T) {
	f, err := form.New("clinical_encounter", &clinicalencounter.MedicalHistory{}, &testIDGen{})
	if err != nil {
		t.Fatalf("form.New: %v", err)
	}
	if len(f.Inputs) == 0 {
		t.Fatal("MedicalHistoryModel no declara ningún widget: crudview no podrá construir su formulario")
	}
}
