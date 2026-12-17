package clinical_encounter

import (
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

const titleMedicalHistory = "Medical history"

// NewView construye el Presenter de las fichas; opts agrega opciones de view (p. ej. view.WithFilter por paciente).
//
// Ejemplo: p := NewView(caller, view.WithFilter(func() model.Model { return &MedicalHistory{PatientId: id} }))
func NewView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &MedicalHistoryList{} })
	return view.New(b, &MedicalHistory{}, append([]view.Option{view.WithTitle(titleMedicalHistory)}, opts...)...)
}

// NewServiceFormView construye el Presenter de «Formulario por servicio».
//
// Ejemplo: p := NewServiceFormView(caller, view.WithOptions(ServiceForm_.FormKind, choices...))
func NewServiceFormView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &ServiceFormList{} })
	return view.New(b, &ServiceForm{}, opts...)
}

// NewServiceChoiceView construye el Presenter que llena la lista de servicios de «Formulario por servicio».
func NewServiceChoiceView(caller router.Caller) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &ServiceChoiceList{} })
	return view.New(b, &ServiceChoice{})
}
