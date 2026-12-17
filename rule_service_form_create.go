package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Create es la regla de asignar un formulario a un servicio: solo uno de los formularios que existen.
func (p *ServiceForm) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if !knownForm(p.FormKind) {
		return crud.RuleAnswer{}, &model.FieldError{Field: ServiceForm_.FormKind, Err: ErrUnknownForm}
	}
	if err := m.fillServiceName(p); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
