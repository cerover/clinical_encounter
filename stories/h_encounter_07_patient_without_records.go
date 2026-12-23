//go:build !wasm

package stories

import (
	clinicalencounter "github.com/cerover/clinical_encounter"
	encounterui "github.com/cerover/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/drive/selectsearch"
	"webtyp.com/components/targetdate"
	"webtyp.com/widget"
)

// PatientWithoutRecordsSaysHowToStart: un paciente sin fichas muestra una lista que dice cómo crear la primera; al
// crearla, aparece en la lista.
var PatientWithoutRecordsSaysHowToStart = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-07",
	Says: "Un paciente sin fichas muestra cómo crear la primera; al crearla aparece en la lista",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		today := setUpDoctorWithTodaySchedule(admin, g)

		g.AddPatient(admin, "11222333-9", "Camila Soto")
		g.BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "09:00", "11222333-9", "Camila Soto", true)

		doc := app.NewSession()
		g.SignIn(doc, "12345678-5", "Dra. Ana Rojas")
		doc.OpenScreen(encounterui.ID)
		selectsearch.Only(doc).Choose("Camila Soto")

		// Camila aún no tiene fichas: la lista dice qué hacer, no un «0 / 0» mudo.
		doc.ExpectPageText(textNoRecords())

		// Elegir la reserva abre su ficha nueva (D30): sin pulsar «+»; el botón ya ofrece deshacer.
		doc.FindButton(crudToggle).ExpectState(widget.Open)
		doc.FillField(clinicalencounter.MedicalHistory_.Reason, "Primera consulta")
		doc.Find(targetdate.NameTargetDate.Class(targetdate.PartRow)).WithText("Primera consulta").ExpectVisible()
	},
}
