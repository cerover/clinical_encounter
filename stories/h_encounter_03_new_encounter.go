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

// NewEncounterPreFillsDoctorAndPatient: la ficha nueva no pide lo que el sistema ya sabe (paciente, doctor, reserva,
// servicio, estado): el doctor solo escribe la atención; al guardar aparece en la lista con su doctor y al elegirla se
// llena el formulario.
var NewEncounterPreFillsDoctorAndPatient = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-03",
	Says: "Ficha nueva no pide paciente, doctor ni estado: el doctor solo escribe la atención; al guardar aparece en la lista con su doctor y al elegirla se llena el formulario",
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

		// Elegir la reserva abre su ficha nueva (D30): sin pulsar «+»; el botón ya ofrece deshacer.
		doc.FindButton(crudToggle).ExpectState(widget.Open)
		// Lo que el sistema ya sabe no se pide: el paciente está arriba, en el selector; el doctor es quien atiende. El
		// CIE-10 tampoco: se pedirá con la licencia médica electrónica.
		for _, known := range []string{
			clinicalencounter.MedicalHistory_.PatientId, clinicalencounter.MedicalHistory_.DoctorId,
			clinicalencounter.MedicalHistory_.ReservationId, clinicalencounter.MedicalHistory_.ServiceId,
			clinicalencounter.MedicalHistory_.Status, clinicalencounter.MedicalHistory_.PatientNameSnapshot,
			clinicalencounter.MedicalHistory_.DoctorNameSnapshot, clinicalencounter.MedicalHistory_.DoctorSpecialtySnapshot,
			clinicalencounter.MedicalHistory_.Cie10Code,
		} {
			doc.FindField(known).ExpectGone()
		}
		doc.FillField(clinicalencounter.MedicalHistory_.Reason, "Dolor de cabeza")
		doc.FillField(clinicalencounter.MedicalHistory_.Diagnostic, "Migraña leve")

		// Aparece en la lista; cerrar y volver a elegirla carga el formulario.
		row := doc.Find(targetdate.NameTargetDate.Class(targetdate.PartRow)).WithText("Dolor de cabeza")
		row.ExpectVisible()
		row.WithText("Dra. Ana Rojas").ExpectVisible() // la fila dice quién atendió
		doc.FindButton(crudToggle).Click()
		row.Click()
		doc.FindField(clinicalencounter.MedicalHistory_.Diagnostic).ExpectValue("Migraña leve")
	},
}
