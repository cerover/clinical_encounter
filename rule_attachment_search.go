package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// Search es la regla de leer adjuntos: solo los de la ficha del filtro, nunca todos; un profesional, solo los de
// fichas de pacientes de su agenda de hoy.
func (p *Attachment) Search(a crud.CurrentUser, filter *Attachment, m *Module) ([]storage.Condition, error) {
	if err := m.canReadVisit(a, filter.MedicalHistoryId); err != nil {
		return nil, err
	}
	return []storage.Condition{storage.Eq(Attachment_.MedicalHistoryId, filter.MedicalHistoryId)}, nil
}

// canReadVisit dice si el usuario puede leer lo que cuelga de la ficha visitID (adjuntos, informe): siempre una ficha
// dada y, para un profesional, de un paciente de su agenda de hoy.
func (m *Module) canReadVisit(a crud.CurrentUser, visitID string) error {
	if visitID == "" {
		return ErrNeedsVisit
	}
	if a.Use != model.SeesOwnRecords {
		return nil
	}
	visit, err := m.GetVisit(m.tenantID, visitID)
	if err != nil {
		return err
	}
	if ok, err := m.patientInMyAgendaToday(a.UserID, visit.PatientId); err != nil {
		return err
	} else if !ok {
		return ErrPatientNotInAgenda
	}
	return nil
}
