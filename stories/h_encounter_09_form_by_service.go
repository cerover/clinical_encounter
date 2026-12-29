package stories

import (
	clinicalencounter "github.com/cerover/clinical_encounter"
	encounterui "github.com/cerover/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/drive/selectsearch"
	"webtyp.com/components/mediaviewer"
	"webtyp.com/components/targetdate"
	"webtyp.com/lang"
	"webtyp.com/layout/crudview"
)

// textReport es la miniatura que abre el informe en el visor (layout/crudview).
var textReport = func() string { return lang.Translate("Report").String() }

// FormChosenByTheBookedService: el mismo paciente va con el mismo gastroenterólogo a Panendoscopía y a consulta. Elegir
// la reserva de Panendoscopía abre el informe (con el examen normal ya escrito) en lugar de motivo, diagnóstico y
// prescripción, y «Informe» lo muestra armado en el visor; la reserva de consulta abre la ficha básica, y en la lista
// sigue la de panendoscopía (FICHA D26, D28, D30).
var FormChosenByTheBookedService = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-09",
	Says: "La reserva de Panendoscopía abre el informe con el examen normal y su PDF en el visor; la de consulta, con el mismo doctor, abre la ficha básica",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		today := setUpDoctorWithTodaySchedule(admin, g)
		g.AddService(admin, "EN001", "Panendoscopía", "90000")
		g.EnableForStaff(admin, "Panendoscopía", "60")
		g.UseFormForService(admin, "Panendoscopía", clinicalencounter.FormPanendoscopy)

		g.AddPatient(admin, "11222333-9", "Juan Pérez")
		g.BookSlot(admin, "Medicina general", "Panendoscopía", "Dra. Ana Rojas", today, "09:00", "11222333-9", "Juan Pérez", true)
		g.BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "10:00", "11222333-9", "Juan Pérez", true)

		doc := app.NewSession()
		g.SignIn(doc, "12345678-5", "Dra. Ana Rojas")
		doc.OpenScreen(encounterui.ID)

		// Panendoscopía: elegir la reserva abre el informe en lugar de los campos de la consulta, ya con el examen
		// normal, y nada se guarda hasta que el doctor cambia algo (D30).
		selectsearch.Only(doc).Choose("09:00")
		doc.FindField(clinicalencounter.EndoscopyReport_.Indication).ExpectValue("Panendoscopía")
		doc.FindField(clinicalencounter.EndoscopyReport_.Pylorus).ExpectValue("Céntrico y permeable.")
		doc.FindField(clinicalencounter.MedicalHistory_.Reason).ExpectGone()
		// Se escribe con los signos de todos los días («2 - 3 mg/ev», «(+)») y queda guardado: al entrar de nuevo está.
		doc.FillField(clinicalencounter.EndoscopyReport_.Premedication, "Midazolam 2 - 3 mg/ev")
		doc.FillField(clinicalencounter.EndoscopyReport_.Conclusion, "Gastropatía eritematosa, ureasa (+), PA 120/80")

		// «Informe» lo arma en el visor de la ficha.
		viewer := doc.Find(mediaviewer.NameMediaViewer.Root())
		viewer.ExpectGone()
		doc.Find(crudview.NameCrudView.Class("child-camera")).WithText(textReport()).Click()
		viewer.ExpectVisible()

		// Consulta con el mismo doctor: la ficha básica; la de panendoscopía sigue en la lista.
		selectsearch.Only(doc).Choose("10:00")
		doc.Find(targetdate.NameTargetDate.Class(targetdate.PartRow)).WithText("Panendoscopía").ExpectVisible()
		doc.FindField(clinicalencounter.MedicalHistory_.Reason).ExpectVisible()
		doc.FindField(clinicalencounter.EndoscopyReport_.Indication).ExpectGone()

		again := app.NewSession()
		g.SignIn(again, "12345678-5", "Dra. Ana Rojas")
		again.OpenScreen(encounterui.ID)
		selectsearch.Only(again).Choose("09:00")
		again.FindField(clinicalencounter.EndoscopyReport_.Premedication).ExpectValue("Midazolam 2 - 3 mg/ev")
		again.FindField(clinicalencounter.EndoscopyReport_.Conclusion).ExpectValue("Gastropatía eritematosa, ureasa (+), PA 120/80")
	},
}
