package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/time"
)

// Create es la regla de agregar un adjunto: la ficha debe existir, seguir abierta y, para un profesional
// (SeesOwnRecords), ser de un paciente de su agenda de hoy, la misma regla que leer la ficha. Le da su número en la
// ficha y la ficha suma uno a sus adjuntos.
func (p *Attachment) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if err := m.canChangeVisit(a, p.MedicalHistoryId); err != nil {
		return crud.RuleAnswer{}, err
	}
	// El adjunto se llama por su número en la ficha (1, 2, 3…), el siguiente al último dado aunque se hayan quitado
	// otros: «adjunto 3» sigue siendo el mismo para quien lo vio. La ficha cuenta los que tiene (la lista lo muestra).
	var visit MedicalHistory
	if err := tx.ReadOne(&visit, p.MedicalHistoryId); err != nil {
		return crud.RuleAnswer{}, err
	}
	visit.AttachmentSeq++
	visit.AttachmentCount++
	if err := tx.UpdateFields(&visit, visit.Id, []string{MedicalHistory_.AttachmentSeq, MedicalHistory_.AttachmentCount}); err != nil {
		return crud.RuleAnswer{}, err
	}
	p.Number = visit.AttachmentSeq
	p.CreatedAt = time.NowNano()
	return crud.ApplyAndPublish(), nil
}

// canChangeVisit dice si el usuario puede cambiar lo que cuelga de la ficha visitID (adjuntos, informe): la ficha
// sigue abierta y, para un profesional, es de un paciente de su agenda de hoy.
func (m *Module) canChangeVisit(a crud.CurrentUser, visitID string) error {
	if visitID == "" {
		return ErrNeedsVisit
	}
	visit, err := m.GetVisit(m.tenantID, visitID)
	if err != nil {
		return err
	}
	if visit.Status == StatusCompleted || visit.Status == StatusCancelled {
		return ErrVisitClosed
	}
	if a.Use == model.SeesOwnRecords {
		if ok, err := m.patientInMyAgendaToday(a.UserID, visit.PatientId); err != nil {
			return err
		} else if !ok {
			return ErrPatientNotInAgenda
		}
	}
	return nil
}
