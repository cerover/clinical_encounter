//go:build !wasm

package stories

import (
	encounterui "github.com/cerover/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/drive/selectsearch"
	"webtyp.com/widget"
)

// AgendaShowsTodayWithStatusAndBlocksPending: el doctor ve solo sus reservas de hoy con RUT, hora y estado;
// la pendiente se ve en la agenda, no se puede elegir y dice que se confirma en recepción.
var AgendaShowsTodayWithStatusAndBlocksPending = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-01",
	Says: "El doctor ve solo sus reservas de hoy con edad, RUT, hora y estado; la pendiente se ve, no se elige y dice que se confirma en recepción",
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

		// Ambas reservas de hoy aparecen con RUT, hora y estado.
		confirmed := selectsearch.Only(doc).Option("Camila Soto")
		confirmed.ExpectVisible()
		doc.ExpectPageText("11222333-9")
		doc.ExpectPageText("09:00 · " + textConfirmed())

		pending := selectsearch.Only(doc).Option("Pedro Lagos")
		pending.ExpectVisible()
		doc.ExpectPageText("22222222-2")
		doc.ExpectPageText("09:30 · " + textPending())

		// La pendiente está deshabilitada (no se elige) y dice por qué; la confirmada sí se elige.
		pending.ExpectState(widget.Disabled)
		doc.ExpectPageText("09:30 · " + textPending() + " · " + textConfirmAtReception())
		confirmed.Click()
		doc.ExpectPageText("Camila Soto")
	},
}
