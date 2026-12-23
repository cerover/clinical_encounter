//go:build !wasm

package stories

import (
	clinicalencounter "github.com/cerover/clinical_encounter"
	encounterui "github.com/cerover/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/drive/selectsearch"
	"webtyp.com/widget"
)

// AgendaOpensOnEntryAndListsEncounters: la agenda abre sola al entrar; al elegir una confirmada se listan las fichas
// de ese paciente.
var AgendaOpensOnEntryAndListsEncounters = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-02",
	Says: "La agenda abre sola al entrar; al elegir una confirmada se listan las fichas de ese paciente, por fecha",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		today := setUpDoctorWithTodaySchedule(admin, g)

		g.AddPatient(admin, "11222333-9", "Camila Soto")
		g.BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "09:00", "11222333-9", "Camila Soto", true)

		// Primera visita del doctor: crea una ficha para Camila Soto.
		doc := app.NewSession()
		g.SignIn(doc, "12345678-5", "Dra. Ana Rojas")
		doc.OpenScreen(encounterui.ID)
		// La agenda abre sola al entrar: Camila Soto es visible sin pulsar el selector.
		selectsearch.Only(doc).Choose("Camila Soto")
		// Elegir la reserva abre su ficha nueva (D30): sin pulsar «+»; el botón ya ofrece deshacer.
		doc.FindButton(crudToggle).ExpectState(widget.Open)
		doc.FillField(clinicalencounter.MedicalHistory_.Reason, "Control anual")
		doc.ExpectPageText("Control anual")

		// Nueva sesión del doctor: la agenda vuelve a abrir sola y al elegir a Camila se lista su ficha.
		doc2 := app.NewSession()
		g.SignIn(doc2, "12345678-5", "Dra. Ana Rojas")
		doc2.OpenScreen(encounterui.ID)
		selectsearch.Only(doc2).Choose("Camila Soto")
		doc2.ExpectPageText("Control anual")
	},
}
