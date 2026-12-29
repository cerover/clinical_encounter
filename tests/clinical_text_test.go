package tests

import (
	"testing"

	clinicalencounter "github.com/cerover/clinical_encounter"
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Lo que un doctor escribe a diario se guarda: presión «120/80», dosis «mg/kg», «(+)», «95%» y respuestas cortas («ok»).
// En las fichas de Pa100T, 3 de cada 10 llevan «/» o «+».
func TestVisitKeepsWhatADoctorWrites(t *testing.T) {
	m := clinicWithPanendoscopy(t)
	openVisit(t, m, "v1", "svc-consulta", "Control")
	for _, text := range []string{"PA 120/80, sat 95%", "Test de ureasa (+)", "ok", "Amoxicilina 500 mg/8 h + omeprazol", "Peso:\t70 kg"} {
		rec := &clinicalencounter.MedicalHistory{Id: "v1", Diagnostic: text}
		err := call(m, op("medical_history", model.Update), &crud.UpdateArgs{IDs: []string{"v1"}, Fields: []string{clinicalencounter.MedicalHistory_.Diagnostic}, Record: rec}, nil)
		if err != nil {
			t.Errorf("«%s» rechazado: %v", text, err)
		}
	}
}
