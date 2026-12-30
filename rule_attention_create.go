package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// Create lleva el paso de la atención a la reserva del profesional que llama. Al dejarla, cuenta como atendida solo si
// quedó una ficha de esa reserva: mirar no la termina.
func (p *Attention) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if p.Step != StepStart && p.Step != StepLeave {
		return crud.RuleAnswer{}, &model.FieldError{Field: Attention_.Step, Err: ErrUnknownStep}
	}
	if m.doctors == nil || m.agenda == nil {
		return crud.ApplyWithoutPublishing(), nil
	}
	staffID, _, _, found, err := m.doctors.StaffByUser(m.tenantID, a.UserID)
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	if !found {
		return crud.RuleAnswer{}, ErrNotProfessional
	}
	if p.Step == StepStart {
		err = m.agenda.StartCare(tx, m.tenantID, p.ReservationId, staffID, a.UserID)
	} else {
		var attended bool
		if attended, err = m.hasVisitOf(tx, p.ReservationId); err == nil {
			err = m.agenda.LeaveCare(tx, m.tenantID, p.ReservationId, staffID, a.UserID, attended)
		}
	}
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyWithoutPublishing(), nil
}

// hasVisitOf dice si la reserva ya tiene ficha.
func (m *Module) hasVisitOf(tx crud.Tx, reservationID string) (bool, error) {
	found := false
	err := tx.ReadAll(func() model.Model { return &MedicalHistory{} },
		crud.Query{Conditions: []storage.Condition{storage.Eq(MedicalHistory_.ReservationId, reservationID)}, Limit: 1},
		func(model.Model) { found = true })
	return found, err
}
