package ui

import (
	clinicalencounter "github.com/cerover/clinical_encounter"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/targetdate"
	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout/crudview"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/svg"
	"webtyp.com/time"
	"webtyp.com/view"
)

// Textos fijos de la pantalla (claves en inglés, traducidas en lang.json).
const (
	textPickPatient lang.Text = "Select a patient from today's agenda..."
	textYears       lang.Text = "years"
	textNotArrived  lang.Text = "Not arrived"
	textWaiting     lang.Text = "Waiting"
	textInCare      lang.Text = "In care"
	textCompleted   lang.Text = "Completed"
	textNoShow      lang.Text = "No show"
	textConflicted  lang.Text = "Conflict"
	// textSave nombra la acción en «No se pudo …» cuando el estado de la atención no llegó a guardarse.
	textSave lang.Text = "save"
	// textNoRecords es lo que muestra la lista sin fichas: qué va ahí y cómo crear la primera.
	textNoRecords        lang.Text = "Choose a patient from today's agenda; if they have no records yet, press + to create the first one"
	textServiceForms     lang.Text = "Form per service"
	textServiceFormsHelp lang.Text = "Which form opens when a service is booked: the panendoscopy report or the basic consultation"
	textFormConsultation lang.Text = "Consultation"
	textFormPanendoscopy lang.Text = "Panendoscopy report"
)

// statusText es la etiqueta visible de un estado de reserva.
func statusText(status string) string {
	switch status {
	case clinicalencounter.ReservationBooked:
		return lang.Translate(textNotArrived).String()
	case clinicalencounter.ReservationWaiting:
		return lang.Translate(textWaiting).String()
	case clinicalencounter.ReservationInCare:
		return lang.Translate(textInCare).String()
	case clinicalencounter.ReservationCompleted:
		return lang.Translate(textCompleted).String()
	case clinicalencounter.ReservationNoShow:
		return lang.Translate(textNoShow).String()
	case clinicalencounter.ReservationConflicted:
		return lang.Translate(textConflicted).String()
	}
	return status
}

// optionOf es la fila del selector para una reserva del día: «Nombre, 66 años» / «09:35 · RUT» (lo que el doctor usa
// en sus documentos) y a la derecha una palabra que dice dónde está el paciente. Solo una en conflicto no se elige.
func optionOf(e clinicalencounter.AgendaEntry) selectsearch.SsOption {
	label := e.PatientName
	if e.PatientAge > 0 {
		label += ", " + fmt.Convert(e.PatientAge).String() + " " + lang.Translate(textYears).String()
	}
	sublabel := e.TimeLabel
	if e.PatientDocument != "" {
		sublabel += " · " + e.PatientDocument
	}
	return selectsearch.SsOption{
		ID:          e.ReservationId,
		Label:       label,
		Sublabel:    sublabel,
		Description: statusText(e.ReservationStatus),
		Disabled:    !clinicalencounter.Attendable(e.ReservationStatus),
	}
}

// doctorAgenda es la agenda del día del profesional con sesión y la reserva elegida. La lista de fichas es el
// presenter estándar de medical_history filtrado por el paciente de esa reserva (view.WithFilter).
type doctorAgenda struct {
	caller    router.Caller
	ids       model.IDGenerator
	zone      time.Zone
	picker    *selectsearch.SelectSearch
	list      *crudview.CrudView
	presenter view.Presenter // las fichas del paciente elegido (el de list)

	opened bool
	agenda clinicalencounter.MyAgendaResult
	chosen clinicalencounter.AgendaEntry
}

// loadAgenda lee la agenda del día y rellena el selector. Si la reserva elegida dejó de poder atenderse, se suelta.
func (a *doctorAgenda) loadAgenda() {
	date := ""
	if a.zone.Name() != "" {
		date = a.zone.Date(time.NowUnix())
	}
	var rows clinicalencounter.MyAgendaResultList
	a.caller.Call(router.Operation{Module: clinicalencounter.ModelName, Entity: clinicalencounter.MyAgendaResultModel.Name, Action: model.Read},
		&crud.ReadArgs{Filter: &clinicalencounter.MyAgendaResult{Date: date}}, &rows, func(err error) {
			if err != nil {
				// La agenda que no se pudo leer lo dice; nunca un «0 / 0» en silencio.
				if a.list != nil {
					a.list.NotifyError(crudview.ActionLoad, err)
				}
				return
			}
			if len(rows) == 0 || rows[0] == nil {
				return
			}
			a.agenda = *rows[0]
			opts := make([]selectsearch.SsOption, len(a.agenda.Entries))
			still := false
			for i, e := range a.agenda.Entries {
				opts[i] = optionOf(e)
				if e.ReservationId == a.chosen.ReservationId && clinicalencounter.Attendable(e.ReservationStatus) {
					a.chosen, still = e, true
				}
			}
			a.picker.SetOptions(opts)
			if a.chosen.ReservationId != "" && !still {
				a.choose("")
			}
		})
}

// choose fija la reserva elegida y recarga la lista (el filtro ahora es su paciente) y abre el formulario de esa
// reserva: su ficha si ya existe; si no, una ficha nueva con el formulario de su servicio y su plantilla, que se guarda
// con el primer cambio del doctor (elegir mal un paciente no deja una ficha vacía).
func (a *doctorAgenda) choose(reservationID string) {
	previous := a.chosen.ReservationId
	a.chosen = clinicalencounter.AgendaEntry{}
	for _, e := range a.agenda.Entries {
		if e.ReservationId == reservationID && clinicalencounter.Attendable(e.ReservationStatus) {
			a.chosen = e
		}
	}
	if previous != a.chosen.ReservationId {
		a.attend(previous, clinicalencounter.StepLeave)
		a.attend(a.chosen.ReservationId, clinicalencounter.StepStart)
	}
	if a.list == nil {
		return
	}
	a.list.Reload(func(err error) {
		if err != nil || a.chosen.ReservationId == "" {
			return
		}
		if id := a.visitOfChosen(); id != "" {
			a.list.SelectID(id)
			return
		}
		a.list.New()
	})
}

// attend avisa que empezó o terminó de atender una reserva y vuelve a leer la agenda, que trae su estado nuevo.
func (a *doctorAgenda) attend(reservationID, step string) {
	if reservationID == "" {
		return
	}
	a.caller.Call(router.Operation{Module: clinicalencounter.ModelName, Entity: clinicalencounter.AttentionModel.Name, Action: model.Create},
		&crud.CreateArgs{Records: []model.Model{&clinicalencounter.Attention{Id: a.ids.NewID(), ReservationId: reservationID, Step: step}}},
		nil, func(err error) {
			if err != nil {
				if a.list != nil {
					a.list.NotifyError(textSave, err)
				}
				return
			}
			a.loadAgenda()
		})
}

// visitOfChosen es la ficha de la reserva elegida entre las listadas, o "" si aún no tiene.
func (a *doctorAgenda) visitOfChosen() string {
	for _, it := range a.presenter.Items() {
		if v, ok := a.presenter.Select(it.ID).(*clinicalencounter.MedicalHistory); ok && v.ReservationId == a.chosen.ReservationId {
			return it.ID
		}
	}
	a.presenter.Deselect()
	return ""
}

// patientFilter es el filtro de cada lectura de fichas: el paciente elegido (ninguno = ninguna ficha).
func (a *doctorAgenda) patientFilter() model.Model {
	return &clinicalencounter.MedicalHistory{PatientId: a.chosen.PatientId}
}

// opening carga la agenda la primera vez que crudview recarga la lista, es decir, al abrir la pantalla.
func (a *doctorAgenda) opening(crudview.ListView) {
	if !a.opened {
		a.opened = true
		a.loadAgenda()
	}
}

// newRecord siembra la ficha nueva con el profesional y la reserva elegida: el doctor no escribe lo que el sistema
// ya sabe. Una reserva de panendoscopía abre su informe en lugar de la consulta (crudview guarda la ficha al instante
// y el informe parte con el examen normal).
func (a *doctorAgenda) newRecord() model.Model {
	rec := &clinicalencounter.MedicalHistory{
		DoctorId:                a.agenda.StaffId,
		DoctorNameSnapshot:      a.agenda.DoctorName,
		DoctorSpecialtySnapshot: a.agenda.DoctorSpecialty,
		Status:                  clinicalencounter.StatusCreated,
	}
	if a.chosen.PatientId != "" {
		rec.PatientId = a.chosen.PatientId
		rec.PatientNameSnapshot = a.chosen.PatientName
		rec.PatientRutSnapshot = a.chosen.PatientDocument
		rec.ReservationId = a.chosen.ReservationId
		rec.ServiceId = a.chosen.ServiceId
		rec.PatientAgeSnapshot = a.chosen.PatientAge
		// El formulario lo decide el servicio reservado (el servidor lo vuelve a fijar desde service_form): el de un
		// procedimiento reemplaza motivo, diagnóstico y prescripción por su informe, y el motivo es el servicio.
		rec.FormKind = a.chosen.FormKind
		if rec.FormKind == clinicalencounter.FormPanendoscopy {
			rec.Reason = a.chosen.ServiceName
		}
	}
	return rec
}

// Screens construye la pantalla «Ficha» para el menú: el doctor elige en el selector una reserva de su día y la lista
// muestra las fichas de ese paciente (día, motivo y doctor). La agenda se carga al abrir la pantalla y se vuelve a
// leer sola cuando el servidor avisa que cambió (view.BrowserDeps.Notices).
func Screens(d view.BrowserDeps) []view.Screen {
	a := &doctorAgenda{
		caller: d.Caller,
		ids:    d.IDs,
		zone:   d.Zone,
		picker: &selectsearch.SelectSearch{Placeholder: textPickPatient, Search: selectsearch.SearchNever, StartOpen: true},
	}
	a.picker.OnSelect = func(id, _ string) { a.choose(id) }
	a.presenter = clinicalencounter.NewView(d.Caller, view.WithFilter(a.patientFilter), view.WithEmpty(textNoRecords))
	if d.Notices != nil {
		d.Notices.Subscribe(clinicalencounter.AgendaChanged, func(events.Event) {
			if a.opened {
				a.loadAgenda()
			}
		})
	}

	v, err := crudview.New(crudview.Config{
		ParentID:   ID,
		Presenter:  a.presenter,
		IDs:        d.IDs,
		Can:        d.Can,
		Scope:      a.picker,
		HideSearch: true,
		List: func(selected *dom.SignalString, onSelect func(model.Item)) crudview.ListView {
			return &targetdate.TargetDate{Zone: d.Zone, Selected: selected, OnSelect: onSelect}
		},
		OnAfterReload: a.opening,
		NewRecord:     a.newRecord,
		Documents:     d.Documents,
	})
	if err != nil {
		// Error de configuración: se ve en la pantalla, nunca un menú al que le falta la ficha sin decir por qué.
		return []view.Screen{{ID: ID, Label: Label, Icon: string(svg.Icon(ID)), PrimaryCard: html.P().Text(err.Error()),
			Permission: model.ResourceOf(&clinicalencounter.MedicalHistoryModel), Help: Label}, serviceFormsScreen(d)}
	}
	a.list = v
	cards := v.Cards() // la ficha en la tarjeta principal; agenda del día y atenciones en la lateral
	return []view.Screen{{
		ID:            ID,
		Label:         Label,
		Icon:          string(svg.Icon(ID)),
		PrimaryCard:   cards.PrimaryCard,
		SecondaryCard: cards.SecondaryCard,
		Focus:         cards.Focus,
		Permission:    model.ResourceOf(&clinicalencounter.MedicalHistoryModel),
		Help:          Label,
	}, serviceFormsScreen(d)}
}

// FormLabel es el texto que ve la administradora para un formulario (clinicalencounter.Form*).
//
// Ejemplo: FormLabel(clinicalencounter.FormPanendoscopy) // "Informe de panendoscopía"
func FormLabel(kind string) string {
	if kind == clinicalencounter.FormPanendoscopy {
		return lang.Translate(textFormPanendoscopy).String()
	}
	return lang.Translate(textFormConsultation).String()
}

// serviceFormsScreen es «Formulario por servicio»: la lista de servicios con formulario propio; elegir el servicio y el
// formulario crea la fila. Un servicio sin fila abre la consulta.
func serviceFormsScreen(d view.BrowserDeps) view.Screen {
	choices := []fmt.KeyValue{
		{Key: clinicalencounter.FormConsultation, Value: FormLabel(clinicalencounter.FormConsultation)},
		{Key: clinicalencounter.FormPanendoscopy, Value: FormLabel(clinicalencounter.FormPanendoscopy)},
	}
	return view.Screen{
		ID:         ServiceFormsID,
		Label:      textServiceForms,
		Icon:       string(svg.Icon(ID)),
		Permission: model.ResourceOf(&clinicalencounter.ServiceFormModel),
		Presenter: clinicalencounter.NewServiceFormView(d.Caller,
			view.WithOptions(clinicalencounter.ServiceForm_.FormKind, choices...),
			view.WithDescription(textServiceFormsHelp)),
		OptionSources: []view.Presenter{clinicalencounter.NewServiceChoiceView(d.Caller)},
	}
}
