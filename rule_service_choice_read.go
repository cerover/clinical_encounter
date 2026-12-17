package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read responde la lectura de service_choice: los servicios activos del catálogo para «Formulario por servicio».
func (p *ServiceChoice) Read(a crud.CurrentUser, filter *ServiceChoice, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	list := ServiceChoiceList{}
	if m.services == nil {
		return &list, nil
	}
	options, err := m.services.ServiceOptions(m.tenantID)
	if err != nil {
		return nil, err
	}
	for _, o := range options {
		list = append(list, &ServiceChoice{Id: o.Key, Name: o.Value})
	}
	return &list, nil
}
