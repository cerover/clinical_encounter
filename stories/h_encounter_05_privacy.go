//go:build !wasm

package stories

import (
	"net/http"

	"webtyp.com/components/drive/selectsearch"

	encounterui "github.com/cerover/clinical_encounter/ui"
	"webtyp.com/apptest"
)

// PrivacyBlocksPatientNotInAgenda: un doctor no ve las fichas de un paciente que no está en su agenda.
var PrivacyBlocksPatientNotInAgenda = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-05",
	Says: "Un doctor no ve las fichas de un paciente que no está en su agenda",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		setUpDoctorWithTodaySchedule(admin, g)
		// Paciente ajeno: existe en la clínica pero NO tiene reserva con la Dra. Ana Rojas.
		g.AddPatient(admin, "22222222-2", "Paciente Ajeno")

		doc := app.NewSession()
		g.SignIn(doc, "12345678-5", "Dra. Ana Rojas")
		doc.OpenScreen(encounterui.ID)
		selectsearch.Only(doc).ExpectNoOption("Paciente Ajeno")

		// Aunque pida directamente las fichas de un paciente ajeno al servidor, el servidor lo rechaza.
		status := doc.StatusOf(g.MedicalHistoryEndpoint + "?filter.patient_id=paciente-ajeno")
		if status == http.StatusOK {
			app.Fatalf("expected server to refuse medical_history for a patient not in doctor's agenda, got %d", status)
		}
	},
}
