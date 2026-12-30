package clinical_encounter

import "webtyp.com/model"

const (
	ErrTenantRequired     model.Invalid  = "tenant_id is required"
	ErrZoneRequired       model.Invalid  = "the clinic's time zone is required (Deps.Zone)"
	ErrQuantity           model.Invalid  = "quantity must be greater than zero"
	ErrSupplyNotFound     model.NotFound = "unknown supply line"
	ErrVisitClosed        model.Conflict = "the visit is closed and can no longer change"
	ErrSupplyUseOff       model.Invalid  = "recording supplies is turned off"
	ErrLineDeducted       model.Conflict = "this line was already deducted from stock"
	ErrLineNotPending     model.Conflict = "line is not pending deduction"
	ErrNotProfessional    model.Invalid  = "only the professional of the visit can complete it"
	ErrPatientNotInAgenda model.Invalid  = "patient is not on your agenda today"
	ErrUnknownStep        model.Invalid  = "unknown attention step"
	// ErrNeedsVisit: un adjunto o un informe siempre pertenece a una ficha.
	ErrNeedsVisit model.Invalid = "this belongs to a medical history; choose one first"
	// ErrUnknownForm: service_form solo acepta los formularios de const.go (Form*).
	ErrUnknownForm model.Invalid = "unknown form for the service"
	// ErrNotPanendoscopy: el informe va solo bajo una ficha con ese formulario; en otra se guardaría sin verse.
	ErrNotPanendoscopy model.Invalid = "the visit does not use the panendoscopy form"
	// ErrVisitClosedAddAddendum: lo que llega para una ficha ya completada va como adenda (D28); la bandeja muestra el
	// texto que no entró.
	ErrVisitClosedAddAddendum model.Conflict = "the visit was already closed: add it as an addendum"
	// ErrVisitStillOpen: una adenda es para una ficha completada; mientras está abierta se escribe en la ficha.
	ErrVisitStillOpen model.Invalid = "the visit is still open: write it in the visit itself"
	// ErrNotVisitDoctor: solo el profesional de la ficha le agrega una adenda.
	ErrNotVisitDoctor model.Invalid = "only the professional of the visit can add an addendum"
)
