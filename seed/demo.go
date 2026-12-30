package seed

import (
	_ "embed"

	clinicalencounter "github.com/cerover/clinical_encounter"
	"github.com/cerover/clinical_encounter/migrate"
	"github.com/cerover/clinical_encounter/ui"
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/document"
	"webtyp.com/events/inprocess"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/orm"
	pdffrontend "webtyp.com/pdf/frontend"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

const (
	demoTenantID     = "demo"
	demoUser         = "demo-user-ana" // médica general: sube los adjuntos de la semilla
	demoDoctorID     = "doc1"
	demoGastroID     = "doc2"
	demoService      = "svc1" // consulta: abre motivo, diagnóstico y prescripción
	demoPanendoscopy = "svc2" // panendoscopía: abre el informe (service_form)
)

// demoServices son los nombres de los servicios de la demo (lo que daría service_catalog).
var demoServices = []struct{ id, name string }{
	{demoService, "Consulta"},
	{demoPanendoscopy, "Panendoscopía"},
}

// demoLetterhead es el diseño de una clínica inventada: la aplicación real lo toma de la pantalla «Institución» (webtyp.com/organization).
var demoLetterhead = document.Letterhead{Unit: "Unidad de Endoscopía", Footer: "Dirección y teléfono de la clínica"}

// Los casos de la demo: quién la usa y dónde. El box de gastroscopía simula la cámara y el joystick cuando el
// computador no los tiene; recepción no es médico, así que ve lo que ve quien no atiende.
var demoCases = []view.DemoCase{
	{Name: "General practice", ActingAs: demoUser},
	{Name: "Gastroscopy room", ActingAs: "demo-user-luis",
		Devices: view.DemoDevices{SimulatesCamera: true, SimulatesJoystick: true}},
	{Name: "Reception", ActingAs: "demo-user-marta"},
}

// demoDoctor es un usuario de la demo que atiende: su ficha de personal.
type demoDoctor struct {
	user, staff, name, specialty string
}

var demoDoctors = []demoDoctor{
	{demoUser, demoDoctorID, "Dra. Soto", "Medicina general"},
	{"demo-user-luis", "doc2", "Dr. Rojas", "Gastroenterología"},
}

// La agenda de hoy de la demo trae un caso por cada estado que recorren las historias (H-ENCOUNTER-01, 02, 07, 08). En
// la agenda del gastroenterólogo (Dr. Rojas) Juan viene a Panendoscopía y el resto a consulta (H-ENCOUNTER-09):
//
//	Juan Pérez   en espera     ficha con adjuntos (una foto y un PDF)
//	María López  sin llegar    se puede atender igual
//	Pedro Soto   en espera     ficha sin adjuntos
//	Ana Díaz     sin llegar    sin fichas: la lista dice cómo crear la primera
type demoPatient struct {
	id, reservation, name, document, birthdate, status string
	minutesFromNow                                     int64
	before                                             string // el estado antes de abrir su ficha
}

var demoPatients = []demoPatient{
	{"pat1", "res1", "Juan Pérez", "12.345.678-9", "1958-04-02", clinicalencounter.ReservationWaiting, 0, ""},
	{"pat2", "res2", "María López", "9.876.543-2", "1980-09-15", clinicalencounter.ReservationBooked, 30, ""},
	{"pat3", "res3", "Pedro Soto", "15.432.198-7", "1972-01-20", clinicalencounter.ReservationWaiting, 60, ""},
	{"pat4", "res4", "Ana Díaz", "20.111.222-3", "1995-06-30", clinicalencounter.ReservationBooked, 90, ""},
}

//go:embed demo_foto.png
var demoPhoto []byte

//go:embed demo_informe.pdf
var demoReport []byte

type fakeDoctorReader struct{}

// StaffByUser responde por cada usuario de la demo: recepción no tiene ficha de médico.
func (fakeDoctorReader) StaffByUser(tenantID, userID string) (string, string, string, bool, error) {
	for _, d := range demoDoctors {
		if d.user == userID {
			return d.staff, d.name, d.specialty, true, nil
		}
	}
	return "", "", "", false, nil
}

func (fakeDoctorReader) UserByStaff(tenantID, staffID string) (string, bool, error) {
	for _, d := range demoDoctors {
		if d.staff == staffID {
			return d.user, true, nil
		}
	}
	return "", false, nil
}

type fakeAgendaReader struct{}

func (fakeAgendaReader) ActiveByStaff(tenantID, staffID string, from, to time.Unix) ([]string, []string, []string, []time.Unix, []string, error) {
	now := time.NowUnix()
	var reservations, patients, services, statuses []string
	var at []time.Unix
	for i, p := range demoPatients {
		reservations = append(reservations, p.reservation)
		patients = append(patients, p.id)
		if staffID == demoGastroID && i == 0 {
			services = append(services, demoPanendoscopy)
		} else {
			services = append(services, demoService)
		}
		at = append(at, now+time.Unix(p.minutesFromNow*60))
		statuses = append(statuses, p.status)
	}
	return reservations, patients, services, at, statuses, nil
}

func (fakeAgendaReader) WatchStaffAgenda(func(string)) {}

// StartCare y LeaveCare cambian el estado de la demo, como lo haría appointment_booking.
func (fakeAgendaReader) StartCare(_ crud.Tx, tenantID, reservationID, staffID, userID string) error {
	for i := range demoPatients {
		if p := &demoPatients[i]; p.reservation == reservationID && p.status != clinicalencounter.ReservationCompleted {
			p.before, p.status = p.status, clinicalencounter.ReservationInCare
		}
	}
	return nil
}

func (fakeAgendaReader) LeaveCare(_ crud.Tx, tenantID, reservationID, staffID, userID string, attended bool) error {
	for i := range demoPatients {
		p := &demoPatients[i]
		if p.reservation != reservationID || p.status != clinicalencounter.ReservationInCare {
			continue
		}
		p.status = p.before
		if attended {
			p.status = clinicalencounter.ReservationCompleted
		}
	}
	return nil
}

type fakeServiceReader struct{}

func (fakeServiceReader) ServiceCard(tenantID, serviceID string) (string, float64, string, bool, error) {
	for _, s := range demoServices {
		if s.id == serviceID {
			return s.name, 0, "", true, nil
		}
	}
	return "", 0, "", false, nil
}

func (fakeServiceReader) ServiceOptions(tenantID string) ([]fmt.KeyValue, error) {
	out := make([]fmt.KeyValue, len(demoServices))
	for i, s := range demoServices {
		out[i] = fmt.KeyValue{Key: s.id, Value: s.name}
	}
	return out, nil
}

type fakePatientReader struct{}

func (fakePatientReader) GetPatient(tenantID, patientID string) (string, string, string, string, bool, error) {
	for _, p := range demoPatients {
		if p.id == patientID {
			return p.name, p.document, "", "", true, nil
		}
	}
	return "", "", "", "", false, nil
}

func (fakePatientReader) PatientBirthdate(tenantID, patientID string) (string, bool, error) {
	for _, p := range demoPatients {
		if p.id == patientID {
			return p.birthdate, true, nil
		}
	}
	return "", false, nil
}

// Demo crea una demostración ejecutable del módulo clinical_encounter sobre una base en memoria con datos semilla.
// Los adjuntos se suben por la misma operación que usa la pantalla, así que necesita el almacén de archivos que
// layout/app fija antes de llamarla.
//
// Ejemplo: demo, err := seed.Demo()
func Demo() (view.Demo, error) {
	ids, err := unixid.NewUnixID()
	if err != nil {
		return view.Demo{}, err
	}
	db := orm.New(mem.New())
	zone, err := time.LoadZone("America/Santiago")
	if err != nil {
		return view.Demo{}, err
	}
	mod, err := clinicalencounter.New(db, clinicalencounter.Deps{
		Publisher: &inprocess.Broker{},
		IDs:       ids,
		TenantID:  demoTenantID,
		Zone:      zone,
		Doctors:   fakeDoctorReader{},
		Agenda:    fakeAgendaReader{},
		Patients:  fakePatientReader{},
		Services:  fakeServiceReader{},
	})
	if err != nil {
		return view.Demo{}, err
	}
	data, err := Load(mod, demoTenantID) // fichas de Juan (visit1) y María (visit2)
	if err != nil {
		return view.Demo{}, err
	}
	// Antes que las fichas: el formulario de cada una se fija al crearla, según el servicio.
	if err := configureForm(mod, demoPanendoscopy, clinicalencounter.FormPanendoscopy); err != nil {
		return view.Demo{}, err
	}
	juan := demoPatients[0]
	baseAt := int64(data.Visits[0].AttentionAt)
	if _, err := mod.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: demoTenantID, Id: "visit1b", PatientId: juan.id, PatientNameSnapshot: juan.name,
		PatientRutSnapshot: juan.document, DoctorId: demoDoctorID, DoctorNameSnapshot: "Dra. Soto",
		DoctorSpecialtySnapshot: "Medicina general", AttentionAt: baseAt - int64(30*time.Day),
		Reason: "Cefalea tensional", Diagnostic: "Cefalea primaria",
	}); err != nil {
		return view.Demo{}, err
	}
	if err := addendum(mod, "visit1b", "Control sin dolor tras reposo."); err != nil {
		return view.Demo{}, err
	}
	if _, err := mod.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: demoTenantID, Id: "visit1c", PatientId: juan.id, PatientNameSnapshot: juan.name,
		PatientRutSnapshot: juan.document, DoctorId: demoDoctorID, DoctorNameSnapshot: "Dr. Morales",
		DoctorSpecialtySnapshot: "Gastroenterología", AttentionAt: baseAt - int64(60*time.Day),
		ServiceId: demoPanendoscopy, Reason: "Panendoscopía",
	}); err != nil {
		return view.Demo{}, err
	}
	if err := endoscopyReport(mod, "visit1c", "Epigastralgia", "Estudio normal"); err != nil {
		return view.Demo{}, err
	}
	if _, err := mod.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: demoTenantID, Id: "visit1d", PatientId: juan.id, PatientNameSnapshot: juan.name,
		PatientRutSnapshot: juan.document, DoctorId: demoDoctorID, DoctorNameSnapshot: "Dra. Soto",
		DoctorSpecialtySnapshot: "Cardiología", AttentionAt: baseAt - int64(90*time.Day),
		Reason: "Control presión arterial", Diagnostic: "Normotenso", Prescription: "Losartán 50 mg cada 24 h",
	}); err != nil {
		return view.Demo{}, err
	}
	pedro := demoPatients[2]
	if _, err := mod.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: demoTenantID, Id: "visit3", PatientId: pedro.id, PatientNameSnapshot: pedro.name,
		PatientRutSnapshot: pedro.document, DoctorId: demoDoctorID, DoctorNameSnapshot: "Dra. Soto",
		DoctorSpecialtySnapshot: "Pediatría", AttentionAt: int64(data.Visits[0].AttentionAt), Reason: "Control", Diagnostic: "Sin hallazgos",
	}); err != nil {
		return view.Demo{}, err
	}
	if err := addendum(mod, "visit3", "Llamó la madre: el niño sigue sin fiebre."); err != nil {
		return view.Demo{}, err
	}
	if err := attach(mod, data.Visits[0].Id, demoPhoto, demoReport); err != nil {
		return view.Demo{}, err
	}
	return view.Demo{
		Label:      ui.Label,
		Timezone:   "America/Santiago",
		Cases:      demoCases,
		Modules:    []crud.Module{mod},
		Migrations: []ddl.Step{{Name: clinicalencounter.Definition.Name, Run: migrate.Migrate}},
		Screens: func(d view.BrowserDeps) []view.Screen {
			return ui.Screens(d)
		},
		DocumentEngines: []document.Engine{pdffrontend.NewEngine()},
		Letterhead:      demoLetterhead,
	}, nil
}

// attach sube cada archivo como un adjunto de la ficha visitID, por la operación de la pantalla «Adjuntos».
func attach(mod *clinicalencounter.Module, visitID string, files ...[]byte) error {
	sender := crud.LoopbackActingAs(nil, demoUser, mod).(router.FileSender)
	op := router.Operation{Module: clinicalencounter.ModelName, Entity: clinicalencounter.AttachmentModel.Name, Action: model.Create}
	for _, f := range files {
		var sendErr error
		row := &clinicalencounter.Attachment{MedicalHistoryId: visitID}
		sender.SendFile(op, row, f, row, func(err error) { sendErr = err })
		if sendErr != nil {
			return sendErr
		}
	}
	return nil
}

// configureForm deja que la reserva del servicio serviceID abra el formulario kind, por la misma operación que usaría
// la configuración de la clínica.
func configureForm(mod *clinicalencounter.Module, serviceID, kind string) error {
	var callErr error
	row := &clinicalencounter.ServiceForm{ServiceId: serviceID, FormKind: kind}
	crud.LoopbackActingAs(nil, demoUser, mod).Call(
		router.Operation{Module: clinicalencounter.ModelName, Entity: clinicalencounter.ServiceFormModel.Name, Action: model.Create},
		&crud.CreateArgs{Records: []model.Model{row}}, nil, func(err error) { callErr = err })
	return callErr
}

// addendum completa la ficha visitID y le agrega una adenda, por las mismas operaciones que usa la pantalla (D28).
func addendum(mod *clinicalencounter.Module, visitID, text string) error {
	caller := crud.LoopbackActingAs(nil, demoUser, mod)
	var callErr error
	caller.Call(router.Operation{Module: clinicalencounter.ModelName, Entity: clinicalencounter.MedicalHistoryModel.Name, Action: model.Update},
		&crud.UpdateArgs{IDs: []string{visitID}, Fields: []string{"status"}, Record: &clinicalencounter.MedicalHistory{Status: clinicalencounter.StatusCompleted}},
		nil, func(err error) { callErr = err })
	if callErr != nil {
		return callErr
	}
	caller.Call(router.Operation{Module: clinicalencounter.ModelName, Entity: clinicalencounter.AddendumModel.Name, Action: model.Create},
		&crud.CreateArgs{Records: []model.Model{&clinicalencounter.Addendum{MedicalHistoryId: visitID, Text: text}}}, nil,
		func(err error) { callErr = err })
	return callErr
}

// endoscopyReport crea un informe de endoscopía para la ficha visitID.
func endoscopyReport(mod *clinicalencounter.Module, visitID, indication, conclusion string) error {
	var callErr error
	row := &clinicalencounter.EndoscopyReport{
		MedicalHistoryId: visitID,
		Indication:       indication,
		Conclusion:       conclusion,
	}
	crud.LoopbackActingAs(nil, demoUser, mod).Call(
		router.Operation{Module: clinicalencounter.ModelName, Entity: clinicalencounter.EndoscopyReportModel.Name, Action: model.Create},
		&crud.CreateArgs{Records: []model.Model{row}}, nil, func(err error) { callErr = err })
	return callErr
}
