//go:build !wasm

package stories

import (
	clinicalencounter "github.com/cerover/clinical_encounter"
	encounterui "github.com/cerover/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/drive/selectsearch"
	"webtyp.com/components/thumbstrip"
)

// OfflineCutAndServerRestartStillConverge prueba que un corte de red y un reinicio del servidor durante una atención
// clínica no pierden lo escrito: queda guardado en el equipo, converge solo al volver la red y el servidor entrega
// la ficha legible a otro navegador (OFFLINE_FIRST D7, D20).
var OfflineCutAndServerRestartStillConverge = apptest.Story[Given]{
	ID: "H-ENCOUNTER-10",
	Says: "Un corte de red y un reinicio del servidor durante una atención no pierden nada: lo escrito y los adjuntos quedan " +
		"«Guardado en este equipo», al volver la red convergen solos y el servidor entrega la ficha y sus adjuntos a otro navegador (D7, D20)",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		today := setUpDoctorWithTodaySchedule(admin, g)
		g.AddPatient(admin, "22333444-K", "Pedro Pérez")
		g.BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "10:00",
			"22333444-K", "Pedro Pérez", true)

		doc := app.NewSession()
		g.SignIn(doc, "12345678-5", "Dra. Ana Rojas")
		doc.OpenScreen(encounterui.ID)
		selectsearch.Only(doc).Choose("Pedro Pérez")

		// Ficha nueva, en línea: el motivo la crea y guarda (igual que H-ENCOUNTER-08).
		doc.FillField(clinicalencounter.MedicalHistory_.Reason, "Dolor abdominal")

		// Se corta el cable de la doctora: el servidor y las demás sesiones siguen de pie.
		doc.LoseNetwork()
		doc.FillField(clinicalencounter.MedicalHistory_.Diagnostic, "Gastritis")
		doc.ChooseFiles(clinicalencounter.Attachment_.File, apptest.File{Name: "receta.pdf", Content: sampleReport})
		doc.ExpectPageText(textSavedHere()) // platformd: «Saved on this device»
		// El adjunto queda en la ficha de este equipo aunque no haya red: se ve como su miniatura («PDF»).
		pdfTile := thumbstrip.NameThumbStrip.Class(thumbstrip.PartTile)
		doc.Find(pdfTile).WithText("PDF").ExpectCount(1)

		// El servidor se reinicia (una actualización) mientras la doctora sigue sin red: ella no lo nota.
		app.RestartServer()
		doc.FillField(clinicalencounter.MedicalHistory_.Prescription, "Omeprazol 20mg, 1 cápsula cada 12 horas por 14 días")
		doc.ExpectPageText(textSavedHere())

		// Vuelve la red: converge solo, sin que la doctora haga nada.
		doc.RegainNetwork()
		doc.ExpectPageText(textAllSynced())                // platformd: «All synced»
		doc.Find(pdfTile).WithText("PDF").ExpectCount(1) // el adjunto sigue en la ficha después de converger

		// Desde otro navegador, que nunca tuvo la copia cifrada local, se lee tal cual: el servidor siempre puede
		// entregar la ficha (Ley 20.584 art. 13; S1 de SECRETS — esto NO es cifrado de punta a punta). Es un
		// navegador nuevo en el equipo de la doctora: un equipo que no está en su box no la deja entrar (H-ACCESS-02).
		other := app.NewSession()
		g.SignIn(other, "12345678-5", "Dra. Ana Rojas")
		other.OpenScreen(encounterui.ID)
		selectsearch.Only(other).Choose("Pedro Pérez")
		other.FindField(clinicalencounter.MedicalHistory_.Diagnostic).ExpectValue("Gastritis")
		other.FindField(clinicalencounter.MedicalHistory_.Prescription).ExpectValue("Omeprazol 20mg, 1 cápsula cada 12 horas por 14 días")
		// El adjunto elegido sin red también llegó: el otro navegador lo ve como su miniatura («PDF»).
		other.Find(pdfTile).WithText("PDF").ExpectCount(1)
	},
}
