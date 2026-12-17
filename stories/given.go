//go:build !wasm

// Package stories trae las historias de usuario de la ficha clínica y la agenda del día del doctor
// (H-ENCOUNTER-01..09). Corre con webtyp.com/apptest contra la app real.
package stories

import (
	"time"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
	encounterui "github.com/veltylabs/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/targetlist"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

const crudToggle = "cv-crudtoggle"

var (
	textConfirmed          = lang.Translate("Confirmed").String()
	textPending            = lang.Translate("Pending").String()
	textConfirmAtReception = lang.Translate("confirm it at reception to attend").String()
	textNoRecords          = lang.Translate("Choose a patient from today's agenda; if they have no records yet, press + to create the first one").String()
	textSaveRecordFirst    = lang.Translate("Save the record first").String()
	textSavedHere          = lang.Translate("Saved on this device").String()
	textAllSynced          = lang.Translate("All synced").String()
)

// samplePhoto es una foto PNG mínima (1×1) y sampleReport un PDF mínimo: lo que el doctor elige en «Adjuntos».
var (
	samplePhoto = []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 2, 0, 0, 0, 144, 119, 83,
		222, 0, 0, 0, 12, 73, 68, 65, 84, 120, 156, 99, 248, 207, 192, 0, 0, 3, 1, 1, 0, 201, 254, 146, 239, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130}
	sampleReport = []byte("%PDF-1.4\n1 0 obj<</Type/Catalog>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n")
)

// Given es lo que las historias de clinical_encounter necesitan de otros dominios, armado por la app.
type Given struct {
	SetUpAdmin             func(ses *apptest.Session)
	OpenDay                func(admin *apptest.Session, day int, opens, closes string)
	AddSpecialty           func(admin *apptest.Session, prefix, name string)
	AddService             func(admin *apptest.Session, sku, name, price string)
	AddProfessionalWithPC  func(admin *apptest.Session, rut, name, specialty string)
	GiveRole               func(admin *apptest.Session, personName, roleName string)
	EnableForStaff         func(admin *apptest.Session, service, durationMin string)
	EnableStaffDay         func(admin *apptest.Session, weekday int)
	AddPatient             func(admin *apptest.Session, rut, name string)
	BookSlot               func(admin *apptest.Session, specialty, service, professional, dateYYYYMMDD, hourHHMM, patientRut, patientName string, confirm bool)
	UseFormForService      func(admin *apptest.Session, service, formKind string) // la reserva del servicio abre ese formulario (service_form)
	SignIn                 func(ses *apptest.Session, rut, personName string)
	PractitionerRole       string
	Timezone               string
	MedicalHistoryEndpoint string
}

// All son las historias de usuario de la atención clínica.
var All = apptest.Stories[Given]{
	AgendaShowsTodayWithStatusAndBlocksPending,
	AgendaOpensOnEntryAndListsEncounters,
	NewEncounterPreFillsDoctorAndPatient,
	LiveAgendaUpdatesWithoutReload,
	PrivacyBlocksPatientNotInAgenda,
	PatientWithoutRecordsSaysHowToStart,
	AttachmentsShowAsTilesAndCrossRemoves,
	FormChosenByTheBookedService,
	OfflineCutAndServerRestartStillConverge,
}

func todayInZone(tz string) (dateYYYYMMDD string, weekday int) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	return now.Format("2006-01-02"), int(now.Weekday())
}

// setUpDoctorWithTodaySchedule prepara la clínica con una doctora (con rol Profesional, PC y horario hoy) lista para
// recibir reservas hoy.
func setUpDoctorWithTodaySchedule(admin *apptest.Session, g Given) (todayDate string) {
	todayDate, todayWD := todayInZone(g.Timezone)
	g.OpenDay(admin, todayWD, "08:00", "20:00")
	if todayWD != int(time.Monday) {
		// GiveRoomWithThisPC asigna el turno del lunes para vincular el PC de la doctora.
		g.OpenDay(admin, int(time.Monday), "08:00", "20:00")
	}
	g.AddSpecialty(admin, "md", "Medicina general")
	g.AddService(admin, "MD001", "Consulta médica", "25000")
	g.AddProfessionalWithPC(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
	g.GiveRole(admin, "Dra. Ana Rojas", g.PractitionerRole)
	g.EnableForStaff(admin, "Consulta médica", "30")
	g.EnableStaffDay(admin, todayWD)
	return todayDate
}

var clsSsOption = selectsearch.ClsSsOption

// clsSsHeader abre de nuevo la lista de reservas: elegir una la cierra.
var clsSsHeader = selectsearch.ClsSsHeader

var clsTargetRow = targetlist.NameTargetList.Class(targetlist.PartRow)

// UseFormForServiceOnScreen: la administradora abre «Formulario por servicio», agrega una fila con el formulario y el
// servicio (por su nombre) y espera verla en la lista. La app lo pasa como Given.UseFormForService.
func UseFormForServiceOnScreen(admin *apptest.Session, service, formKind string) {
	admin.OpenScreen(encounterui.ServiceFormsID)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open)
	admin.ChooseOptionWithText(clinicalencounter.ServiceForm_.FormKind, encounterui.FormLabel(formKind))
	admin.ChooseOptionWithText(clinicalencounter.ServiceForm_.ServiceId, service)
	admin.Find(clsTargetRow).WithText(service).ExpectVisible()
	admin.FindButton(crudToggle).Click()
}
