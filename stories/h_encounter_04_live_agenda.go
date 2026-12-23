//go:build !wasm

package stories

import (
	encounterui "github.com/cerover/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/drive/selectsearch"
)

// LiveAgendaUpdatesWithoutReload: la recepción confirma una reserva y la agenda del doctor la muestra sin recargar.
var LiveAgendaUpdatesWithoutReload = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-04",
	Says: "La recepción confirma una reserva y la agenda del doctor la muestra sin recargar (2 sesiones)",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		today := setUpDoctorWithTodaySchedule(admin, g)
		g.AddPatient(admin, "11222333-9", "Camila Soto")

		// Sesión 2: la doctora ya está mirando su agenda vacía.
		doc := app.NewSession()
		g.SignIn(doc, "12345678-5", "Dra. Ana Rojas")
		doc.OpenScreen(encounterui.ID)

		// Sesión 1: recepción reserva y confirma la hora de hoy.
		g.BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "09:00", "11222333-9", "Camila Soto", true)

		// Sesión 2: sin recargar ni cambiar de pantalla, aparece Camila Soto en la agenda.
		selectsearch.Only(doc).ExpectOption("Camila Soto")
	},
}
