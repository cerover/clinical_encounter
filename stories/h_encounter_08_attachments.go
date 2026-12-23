//go:build !wasm

package stories

import (
	clinicalencounter "github.com/cerover/clinical_encounter"
	encounterui "github.com/cerover/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/drive/selectsearch"
	"webtyp.com/components/mediaviewer"
	"webtyp.com/components/photocapture"
	"webtyp.com/components/targetdate"
	"webtyp.com/components/thumbstrip"
	"webtyp.com/layout/crudview"
	"webtyp.com/widget"
)

// AttachmentsShowAsTilesAndCrossRemoves: en una ficha nueva, «Adjuntos» espera a que la ficha exista; ya guardada,
// cada archivo elegido es una miniatura (la foto se ve, el PDF muestra su tipo), tocarla la abre en el visor de la
// ficha, fijo sobre las miniaturas, su ✕ la quita y «Tomar foto» agrega fotos desde la cámara, que sigue encendida
// entre una y otra (FICHA D7, D11, D12, D16).
var AttachmentsShowAsTilesAndCrossRemoves = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-08",
	Says: "Los adjuntos de una ficha se ven como miniaturas: la foto se ve, el PDF muestra su tipo, tocarlo lo abre en el visor, la ✕ lo quita y «Tomar foto» agrega una foto desde la cámara",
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

		// Ficha nueva (abierta al elegir la reserva): los adjuntos esperan a que la ficha se guarde.
		// Elegir la reserva abre su ficha nueva (D30): sin pulsar «+»; el botón ya ofrece deshacer.
		doc.FindButton(crudToggle).ExpectState(widget.Open)
		doc.ExpectPageText(textSaveRecordFirst())

		// Al escribir el motivo la ficha se guarda; desde ahí cada archivo elegido es un adjunto, y varios se eligen
		// juntos: cada uno sube por su cuenta y queda como su miniatura.
		doc.FillField(clinicalencounter.MedicalHistory_.Reason, "Panendoscopía")
		doc.Find(targetdate.NameTargetDate.Class(targetdate.PartRow)).WithText("Panendoscopía").ExpectVisible()
		tiles := doc.Find(thumbstrip.NameThumbStrip.Class(thumbstrip.PartTile))
		doc.ChooseFiles(clinicalencounter.Attachment_.File,
			apptest.File{Name: "foto.png", Content: samplePhoto},
			apptest.File{Name: "informe.pdf", Content: sampleReport})
		tiles.ExpectCount(2)
		doc.Find(thumbstrip.NameThumbStrip.Class(thumbstrip.PartUpload)).ExpectGone()
		// La foto se ve: su miniatura muestra la imagen (las más nuevas van primero, así que se busca por su tipo).
		doc.Find(thumbstrip.NameThumbStrip.Class(thumbstrip.PartImage)).WithAttr("alt", "PNG").ExpectVisible()
		// La miniatura de un archivo que no es foto dice su tipo («PDF»).
		pdf := tiles.WithText("PDF")
		pdf.ExpectCount(1)

		// Tocar el PDF lo abre en el visor de la ficha, sobre las miniaturas; la lista de fichas sigue a la derecha (D16).
		viewer := doc.Find(mediaviewer.NameMediaViewer.Root())
		records := doc.Find(crudview.NameCrudView.Class("list"))
		viewer.ExpectGone()
		pdf.Child(thumbstrip.NameThumbStrip.Class(thumbstrip.PartOpen)).Click()
		viewer.ExpectVisible()
		records.ExpectVisible()

		// La ✕ del visor lo cierra: sin archivo abierto no ocupa lugar.
		doc.Find(mediaviewer.NameMediaViewer.Class(mediaviewer.PartClose)).Click()
		viewer.ExpectGone()

		// La ✕ del PDF pide confirmar y, confirmado, lo quita: queda solo la foto.
		pdf.Child(thumbstrip.NameThumbStrip.Class(thumbstrip.PartRemove)).Click()
		doc.Find(crudview.NameCrudView.Class("delconfirm-btn-danger")).Click()
		tiles.ExpectCount(1)
		pdf.ExpectCount(0)

		// La casilla «Cámara» abre en el visor la primera cámara que encuentra el navegador (webcam o la capturadora
		// del endoscopio); cada foto es un adjunto más y la cámara sigue encendida para la siguiente: una
		// panendoscopía lleva varias fotos seguidas. La misma casilla, ahora «Cerrar cámara», la apaga (D11, D16).
		cameraTile := doc.Find(crudview.NameCrudView.Class("child-camera"))
		cameraTile.Click()
		camera := doc.Find(photocapture.NamePhotoCapture.Root())
		camera.ExpectVisible()
		viewer.ExpectGone()
		shoot := doc.Find(photocapture.NamePhotoCapture.Class(photocapture.PartShoot)).WithAttr("aria-disabled", "false")
		shoot.Click()
		tiles.ExpectCount(2)
		camera.ExpectVisible()
		shoot.Click()
		tiles.ExpectCount(3)
		cameraTile.Click()
		camera.ExpectGone()
		tiles.ExpectCount(3)

		// La ✕ de la cámara está en su esquina superior derecha y la apaga: lo que la cierra se ve parte de ella.
		cameraTile.Click()
		camera.ExpectVisible()
		camera.Child(photocapture.NamePhotoCapture.Class(photocapture.PartClose)).Click()
		camera.ExpectGone()
	},
}
