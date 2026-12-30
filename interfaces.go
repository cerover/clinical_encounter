package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/time"
)

// RecipeReader es la parte de service_catalog que este módulo utiliza.
// Ejemplo: ids, qtys, err := r.ServiceRecipe("t1", "svc1")
type RecipeReader interface {
	ServiceRecipe(tenantId, serviceId string) (itemIds []string, quantities []float64, err error)
}

// RoomFinder es la parte de room_layout que este módulo utiliza.
// Ejemplo: roomID, ok, err := f.RoomOfOccupant("t1", "doc1", at)
type RoomFinder interface {
	RoomOfOccupant(tenantID, occupantID string, at time.Unix) (roomID string, found bool, err error)
}

// SupplyStock es la parte de supply_manager que este módulo utiliza.
// Ejemplo: cost, err := s.UseInRoom("t1", "room1", "item1", 2, "encounter", "enc1", "u1")
type SupplyStock interface {
	UseInRoom(tenantId, roomId, itemId string, quantity float64, docType, docId, by string) (int64, error)
}

// DoctorReader resuelve qué profesional clínico corresponde a una cuenta de usuario, y al revés.
// Ejemplo: staffID, name, spec, ok, err := d.StaffByUser("t1", "u1")
// Ejemplo: userID, ok, err := d.UserByStaff("t1", "doc1")
type DoctorReader interface {
	StaffByUser(tenantID, userID string) (staffID, name, specialty string, found bool, err error)
	UserByStaff(tenantID, staffID string) (userID string, found bool, err error)
}

// StaffAgenda es la parte de appointment_booking que este módulo usa: las reservas activas de un profesional en
// [from, to) con su estado (los valores Reservation* de const.go), el aviso de cada cambio de su agenda y el paso de
// una reserva a «en atención» y de ahí a atendida.
// Ejemplo: resIDs, patIDs, svcIDs, starts, statuses, err := a.ActiveByStaff("t1", "doc1", from, to)
// Ejemplo: a.WatchStaffAgenda(func(staffID string) { … })
// Ejemplo: err := a.StartCare(tx, "t1", "res1", "doc1", "u1")
// Ejemplo: err := a.LeaveCare(tx, "t1", "res1", "doc1", "u1", true) // true: escribió en la ficha
type StaffAgenda interface {
	ActiveByStaff(tenantID, staffID string, from, to time.Unix) (reservationIDs, patientIDs, serviceIDs []string, startTimes []time.Unix, statuses []string, err error)
	WatchStaffAgenda(fn func(staffID string))
	StartCare(tx crud.Tx, tenantID, reservationID, staffID, userID string) error
	LeaveCare(tx crud.Tx, tenantID, reservationID, staffID, userID string, attended bool) error
}

// PatientReader es la parte de client_directory que este módulo usa.
// Ejemplo: name, doc, _, _, ok, err := p.GetPatient("t1", "p1")
// Ejemplo: birth, ok, err := p.PatientBirthdate("t1", "p1") // "YYYY-MM-DD", "" si no la tiene
type PatientReader interface {
	GetPatient(tenantID, id string) (name, documentNumber, phone, email string, found bool, err error)
	PatientBirthdate(tenantID, id string) (birthdate string, found bool, err error)
}

// ServiceReader es la parte de service_catalog que este módulo usa: el nombre del servicio de una reserva y los
// servicios activos para elegir en «Formulario por servicio».
// Ejemplo: name, _, _, _, err := s.ServiceCard("t1", "svc1")
// Ejemplo: opts, err := s.ServiceOptions("t1") // [{Key: "svc1", Value: "Panendoscopía"}]
type ServiceReader interface {
	ServiceCard(tenantId, serviceId string) (name string, price float64, currency string, active bool, err error)
	ServiceOptions(tenantID string) ([]fmt.KeyValue, error)
}

// Notifier avisa, sin datos, a los navegadores donde un usuario tiene sesión (la app pasa backend.Deps.Notices).
// Ejemplo: n.Notify(userID, AgendaChanged)
type Notifier interface {
	Notify(userID, topic string)
}

// PatientsOfUser entrega los pacientes de la agenda de hoy de una cuenta (la app pasa appointment_booking): las
// reglas de sincronía bajan sus fichas.
// Ejemplo: ids, err := p.PatientsOf("u1")
type PatientsOfUser interface {
	PatientsOf(userID string) ([]string, error)
}

// VisitsOfPatients entrega las fichas de esos pacientes (este mismo módulo, que la app busca al preguntar porque las
// reglas se declaran antes de armarlo).
// Ejemplo: ids, err := v.VisitsOf([]string{"p1"})
type VisitsOfPatients interface {
	VisitsOf(patientIDs []string) ([]string, error)
}
