package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/time"
)

// Create es la regla de negocio de crear medical_history desde la pantalla «Ficha»: completa la hora de atención
// (el doctor no la escribe), su día en la zona de la clínica, el formulario que abre el servicio reservado
// (service_form), el estado inicial y la marca de actualización; con SeesOwnRecords solo permite crear
// fichas del propio profesional para un paciente que está en su agenda del día.
func (p *MedicalHistory) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if a.Use == modelSeesOwn {
		if ok, err := m.patientInMyAgendaToday(a.UserID, p.PatientId); err != nil {
			return crud.RuleAnswer{}, err
		} else if !ok {
			return crud.RuleAnswer{}, ErrPatientNotInAgenda
		}
	}
	if p.Status == "" {
		p.Status = StatusCreated
	}
	if p.AttentionAt == 0 {
		p.AttentionAt = time.NowUnix()
	}
	if err := m.fillServerFields(p); err != nil {
		return crud.RuleAnswer{}, err
	}
	p.UpdatedAt = time.NowNano()
	return crud.ApplyAndPublish(), nil
}

// fillServerFields completa lo que decide el servidor y nunca el navegador: el día de la atención en la zona de la
// clínica y el formulario de la ficha según su servicio (service_form).
func (m *Module) fillServerFields(p *MedicalHistory) error {
	p.AttentionDate = m.zone.Date(p.AttentionAt)
	kind, err := m.formOf(p.ServiceId)
	if err != nil {
		return err
	}
	p.FormKind = kind
	return nil
}
