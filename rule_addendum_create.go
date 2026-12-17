package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/time"
)

// Create es la regla de agregar una adenda (D28): la ficha existe y está completada, y quien escribe es su
// profesional; el autor y la hora los pone el servidor.
func (p *Addendum) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if p.MedicalHistoryId == "" {
		return crud.RuleAnswer{}, ErrNeedsVisit
	}
	var visit MedicalHistory
	if err := tx.ReadOne(&visit, p.MedicalHistoryId); err != nil {
		return crud.RuleAnswer{}, err
	}
	switch visit.Status {
	case StatusCompleted:
	case StatusCancelled:
		return crud.RuleAnswer{}, ErrVisitClosed
	default:
		return crud.RuleAnswer{}, ErrVisitStillOpen
	}
	ok, err := m.isVisitDoctor(a.UserID, &visit)
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	if !ok {
		return crud.RuleAnswer{}, ErrNotVisitDoctor
	}
	p.AuthorId, p.AuthorName = visit.DoctorId, visit.DoctorNameSnapshot
	p.CreatedAt = time.NowNano()
	return crud.ApplyAndPublish(), nil
}
