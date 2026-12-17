package clinical_encounter

import (
	"webtyp.com/crud"
)

// Delete es la regla de quitar un adjunto (✕): solo mientras la ficha sigue abierta; lo que quedó al cerrar la
// atención no se toca. La ficha resta uno a sus adjuntos.
func (p *Attachment) Delete(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if err := m.canChangeVisit(a, p.MedicalHistoryId); err != nil {
		return crud.RuleAnswer{}, err
	}
	// La ficha resta uno a sus adjuntos; el número del quitado no se vuelve a dar (D33).
	var visit MedicalHistory
	if err := tx.ReadOne(&visit, p.MedicalHistoryId); err != nil {
		return crud.RuleAnswer{}, err
	}
	if visit.AttachmentCount > 0 {
		visit.AttachmentCount--
	}
	if err := tx.UpdateFields(&visit, visit.Id, []string{MedicalHistory_.AttachmentCount}); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
