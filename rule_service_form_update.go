package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Update es la regla de cambiar el formulario de un servicio: solo uno de los formularios que existen.
func (next *ServiceForm) Update(a crud.CurrentUser, tx crud.Tx, old *ServiceForm, fields []string, m *Module) (crud.RuleAnswer, error) {
	if err := m.fillServiceName(next); err != nil {
		return crud.RuleAnswer{}, err
	}
	if !knownForm(next.FormKind) {
		return crud.RuleAnswer{}, &model.FieldError{Field: ServiceForm_.FormKind, Err: ErrUnknownForm}
	}
	return crud.ApplyAndPublish(), nil
}
