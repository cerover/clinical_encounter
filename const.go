package clinical_encounter

// Estado de la visita — ciclo de vida alineado con FHIR
const (
	StatusCreated    = "created"     // agendado, aún no en clínica
	StatusArrived    = "arrived"     // paciente registrado en recepción
	StatusTriaged    = "triaged"     // enfermera tomó signos vitales, esperando al doctor
	StatusInProgress = "in_progress" // doctor comenzó la consulta
	StatusCompleted  = "completed"
	StatusCancelled  = "cancelled"
)

// Formularios de la ficha (medical_history.form_kind, service_form.form_kind).
const (
	FormConsultation = "consultation" // motivo, diagnóstico y prescripción
	FormPanendoscopy = "panendoscopy" // el informe de panendoscopía (endoscopy_report) en lugar de los campos de la consulta
)

// Estado de la línea de insumos del encuentro
const (
	SupplyPlanned          = "planned"
	SupplyDeducted         = "deducted"
	SupplyPendingDeduction = "pending_deduction"
)

const TopicVisitCompleted = "clinical_encounter.visit.completed"

// AgendaChanged es el aviso que recibe el navegador del profesional cuando cambia una reserva de su agenda: la
// pantalla vuelve a leer my_agenda_result.
const AgendaChanged = "clinical_encounter.agenda.changed"

// Estados de reserva que entrega StaffAgenda (contrato con appointment_booking, valores planos): dónde está el
// paciente.
const (
	ReservationBooked     = "BOOKED" // tiene la hora y no figura como llegado
	ReservationWaiting    = "WAITING"
	ReservationInCare     = "IN_CARE"
	ReservationCompleted  = "COMPLETED"
	ReservationNoShow     = "NO_SHOW"
	ReservationConflicted = "CONFLICTED"
)

// Pasos de una atención (attention.step): lo que la pantalla «Ficha» le avisa al servidor.
const (
	StepStart = "START" // el profesional abrió la ficha del paciente
	StepLeave = "LEAVE" // pasó a otro paciente
)

// Attendable dice si una reserva con ese estado abre la ficha del paciente. El profesional atiende aunque recepción no
// haya marcado la llegada; solo una en conflicto se resuelve antes en recepción.
func Attendable(reservationStatus string) bool {
	switch reservationStatus {
	case ReservationBooked, ReservationWaiting, ReservationInCare, ReservationCompleted, ReservationNoShow:
		return true
	}
	return false
}
