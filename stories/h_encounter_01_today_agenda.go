//go:build !wasm

package stories

import (
	encounterui "github.com/cerover/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/drive/selectsearch"
)

// AgendaShowsWhereEachPatientIs: el doctor ve solo sus reservas de hoy con RUT, hora y dónde está cada paciente;
// puede atender a quien recepción no marcó como llegado.
var AgendaShowsWhereEachPatientIs = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-01",
	Says: "El doctor ve solo sus reservas de hoy con edad, RUT, hora y dónde está cada paciente; al elegir a quien no figura como llegado queda «En atención»",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		today := setUpDoctorWithTodaySchedule(admin, g)

		g.AddPatient(admin, "11222333-9", "Camila Soto")
		g.AddPatient(admin, "22222222-2", "Pedro Lagos")
		g.BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "09:00", "11222333-9", "Camila Soto", true)
		g.BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "09:30", "22222222-2", "Pedro Lagos", false)

		doc := app.NewSession()
		g.SignIn(doc, "12345678-5", "Dra. Ana Rojas")
		doc.OpenScreen(encounterui.ID)

		arrived := selectsearch.Only(doc).Option("Camila Soto")
		arrived.ExpectVisible()
		doc.ExpectPageText("09:00 · 11222333-9")
		doc.ExpectPageText(textWaiting())

		missing := selectsearch.Only(doc).Option("Pedro Lagos")
		missing.ExpectVisible()
		doc.ExpectPageText("09:30 · 22222222-2")
		doc.ExpectPageText(textNotArrived())

		missing.Click()
		doc.ExpectPageText(textInCare())
	},
}
