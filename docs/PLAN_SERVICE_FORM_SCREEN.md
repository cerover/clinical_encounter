---
PLAN: "feat(clinical_encounter): pantalla «Formulario por servicio» (FICHA D36)"
EXECUTOR: local
REVIEWER: none
---

> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio. Este repo tiene trabajo sin publicar de la ola de la
> ficha clínica (`git status`: `definition.go`, `stories/`…): no lo reviertas ni lo apartes; trabaja encima.
> Termina por tu cuenta: cuando la verificación de entrega pase, marca la fila en el master y sigue.

# Plan: «Formulario por servicio» (FICHA_CLINICA D36 = P23 A)

## Por qué
La tabla `service_form` (D26) dice qué formulario abre la reserva de cada servicio (consulta o informe de
panendoscopía), pero ninguna pantalla la edita: solo `seed/demo.go` y los tests la llenan. En producción la
administradora no puede activar el informe, y la historia `H-ENCOUNTER-09` entra en pánico porque
`Given.UseFormForService` no tiene por dónde hacerlo.

## Requisitos
- `webtyp/apptest` con `Session.ChooseOptionWithText` (fila F7a del master `veltylabs/mjosefa-cms/docs/FICHA_CLINICA_DOCUMENTOS_MASTER_PLAN.md`).
  En `stories/go.mod`: `replace webtyp.com/apptest => ../../../../webtyp/apptest`; `go mod tidy`.

## Herramientas
```bash
go install webtyp.com/devflow/cmd/gotest@latest
go install webtyp.com/lang/cmd/langc@latest
(cd ~/Dev/Project/webtyp/definitionc && go install ./cmd/definitionc)   # el local, con D94-wire-allow; nunca @latest
```

## Búsqueda en el ecosistema
- **Reusa** el mecanismo del framework para listas de otra tabla: campo con `Options: &<Modelo>` + presenter en
  `view.Screen.OptionSources`; `layout` llena y refresca la lista sola (`webtyp/layout/app/menu.go:119`, `wireOptions`).
- **Copia el patrón** de `appointment_booking`: entidad de solo lectura `service_option` (`definition.go:452`,
  `rule_service_option_read.go`) servida por `service_catalog.Module.ServiceOptions` (`service_catalog/category_options.go:26`).
  Aquí se llama `service_choice` para no chocar con `service_option` (el `layout` busca la fuente por nombre de modelo).
- El `*servicecatalog.Module` que recibe `Deps.Services` ya cumple `ServiceOptions`, en el servidor
  (`mjosefa-cms/config/backend/backend.go:175`) y sin conexión (`mjosefa-cms/config/offline.go:118`).
- `model.Field.ServerOnly` (`webtyp/model/field.go:172`): el servidor lo escribe, viaja para leerse y el formulario no lo muestra.

## Etapa 1 — contrato y modelo
> **Corrección (2026-12-15):** `service_form` lleva `id` propio y `service_id` único, no clave; ver `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` paso 15, que manda sobre lo de abajo.
1. `interfaces.go`: `ServiceReader` gana un método (import `"webtyp.com/fmt"`):
```go
// ServiceReader es la parte de service_catalog que este módulo usa: el nombre del servicio de una reserva y los
// servicios activos para elegir en «Formulario por servicio».
// Ejemplo: name, _, _, _, err := s.ServiceCard("t1", "svc1")
// Ejemplo: opts, err := s.ServiceOptions("t1") // [{Key: "svc1", Value: "Panendoscopía"}]
type ServiceReader interface {
	ServiceCard(tenantId, serviceId string) (name string, price float64, currency string, active bool, err error)
	ServiceOptions(tenantID string) ([]fmt.KeyValue, error)
}
```
2. `definition.go`:
   - Nueva entidad, justo antes de `ServiceFormModel`:
```go
// ServiceChoiceModel son los servicios activos del catálogo para elegir en «Formulario por servicio»: solo lectura, los
// entrega Deps.Services (ServiceReader.ServiceOptions).
var ServiceChoiceModel = model.Definition{
	Name:  "service_choice",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), OmitEmpty: true, DB: &model.FieldDB{PK: true}},
		{Name: "name", Type: model.Text(), OmitEmpty: true, Item: model.ItemLabel},
	},
}
```
   - `ServiceFormModel.Fields` queda así (agrega `input` a los imports si falta):
```go
		{Name: "service_id", Type: input.Select(), Label: "Service", DB: &model.FieldDB{PK: true}, NotNull: true, Options: &ServiceChoiceModel},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "form_kind", Type: input.Select(), Label: "Form", NotNull: true, Item: model.ItemBadge},
		{Name: "service_name", Type: model.Text(), OmitEmpty: true, ServerOnly: true, Item: model.ItemLabel},
```
   - `Definition.Entities`: agrega `ServiceChoiceModel` después de `ServiceFormModel`.
3. Corre `definitionc` en la raíz del módulo: regenera `definition_gen.go` y crea `rule_service_choice_read.go`.

## Etapa 2 — reglas
1. `rule_service_choice_read.go` (copia de `appointment_booking/rule_service_option_read.go`):
```go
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
```
2. `rule_service_form_create.go`: después de la validación de `knownForm`, guarda el nombre que la lista muestra:
```go
	if m.services != nil {
		name, _, _, _, err := m.services.ServiceCard(m.tenantID, p.ServiceId)
		if err != nil {
			return crud.RuleAnswer{}, err
		}
		p.ServiceName = name
	}
```
3. `rule_service_form_update.go`: antes de `knownForm`, solo `next.ServiceName = old.ServiceName`. Que el servicio
   no cambie ya lo asegura `crud`: `service_id` es la clave y `crud` rechaza cambiarla con `crud.ErrInvalidField`
   («crud: immutable field») antes de llamar a la regla. No hay error propio.

## Etapa 3 — presenters y pantalla
1. `view.go`, después de `NewView`:
```go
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
```
   `ServiceChoiceList` cumple `model.TableSlice` solo con el `definitionc` de ARCHITECTURE D94-wire-allow instalado desde local; si no compila, ese `definitionc` no está instalado: nunca escribas `Allow()` a mano.
2. `ui/module.go`, agrega:
```go
// ServiceFormsID es la pantalla «Formulario por servicio»: qué formulario abre la reserva de cada servicio.
const ServiceFormsID = ID + ".service_forms"
```
3. `ui/browser.go`:
   - Textos, en el bloque `const` del archivo:
```go
	textServiceForms     lang.Text = "Form per service"
	textServiceFormsHelp lang.Text = "Which form opens when a service is booked: the panendoscopy report or the basic consultation"
	textFormConsultation lang.Text = "Consultation"
	textFormPanendoscopy lang.Text = "Panendoscopy report"
```
   - Funciones nuevas:
```go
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
		ID:            ServiceFormsID,
		Label:         textServiceForms,
		Icon:          string(svg.Icon(ID)),
		Permission:    model.ResourceOf(&clinicalencounter.ServiceFormModel),
		Presenter: clinicalencounter.NewServiceFormView(d.Caller,
			view.WithOptions(clinicalencounter.ServiceForm_.FormKind, choices...),
			view.WithDescription(textServiceFormsHelp)),
		OptionSources: []view.Presenter{clinicalencounter.NewServiceChoiceView(d.Caller)},
	}
}
```
     (import `"webtyp.com/fmt"` si falta).
   - `Screens`: las dos salidas devuelven también la pantalla nueva: en la de error,
     `return []view.Screen{{…la de hoy…}, serviceFormsScreen(d)}`; al final, `return []view.Screen{{…la de hoy…}, serviceFormsScreen(d)}`.
4. `langc sync .` y completa en `lang.json` el español: «Formulario por servicio», «Qué formulario abre la reserva de
   un servicio: el informe de panendoscopía o la consulta básica», «Consulta», «Informe de panendoscopía», «Servicio»,
   «Formulario».

## Etapa 4 — historia
1. `stories/given.go`: agrega
```go
var clsTargetRow = targetlist.NameTargetList.Class(targetlist.PartRow)

// UseFormForServiceOnScreen: la administradora abre «Formulario por servicio», agrega una fila con el formulario y el
// servicio (por su nombre) y espera verla en la lista. La app lo pasa como Given.UseFormForService.
func UseFormForServiceOnScreen(admin *apptest.Session, service, formKind string) {
	admin.OpenScreen(encounterui.ServiceFormsID)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open)
	admin.ChooseOptionWithText(clinicalencounter.ServiceForm_.FormKind, encounterui.FormLabel(formKind))
	admin.ChooseOptionWithText(clinicalencounter.ServiceForm_.ServiceId, service)
	admin.Find(clsTargetRow).WithText(service).ExpectVisible()
	admin.FindButton(crudToggle).Click()
}
```
   (imports: `"webtyp.com/components/targetlist"`, `"webtyp.com/widget"` y `encounterui "github.com/veltylabs/clinical_encounter/ui"` si faltan).
2. `stories/h_encounter_09_form_by_service.go`: borra su línea `//go:build !wasm` y la línea en blanco que la sigue
   (**project-layout** «Sides»). Las demás historias del módulo con esa etiqueta no se tocan en este plan.

## Etapa 5 — tests del módulo
1. Dobles de `ServiceReader` ganan `ServiceOptions`: `tests/agenda_test.go` (`fakeServiceReader`) devuelve `nil, nil`;
   `tests/endoscopy_report_test.go` (`panendoscopyServices`) devuelve
   `[]fmt.KeyValue{{Key: panendoscopyService, Value: "Panendoscopía"}}, nil`, y su `ServiceCard` sigue igual.
2. En `tests/endoscopy_report_test.go`, tres tests nuevos con el mismo armado que `clinicWithPanendoscopy`:
   - `TestServiceChoiceListsCatalogServices`: leer `service_choice` devuelve una fila `{Id: panendoscopyService, Name: "Panendoscopía"}`.
   - `TestServiceFormKeepsServiceName`: crear `service_form` con `panendoscopyService` y leerlo devuelve `ServiceName` = el nombre que da `ServiceCard`.
   - `TestServiceFormServiceCannotChange`: actualizar una fila cambiando `ServiceId` devuelve un error que contiene `crud.ErrInvalidField.Error()`.

## Verificación de entrega
```bash
cd ~/Dev/Project/veltylabs/modules/clinical_encounter
go build . ./migrate/... ./seed/... && GOOS=js GOARCH=wasm go vet ./ui/
gotest                      # verde
(cd stories && go vet ./...)
langc sync .                # sin pendientes
```
La historia `H-ENCOUNTER-09` corre en `mjosefa-cms` (fila F7c del master). Marca F7b 🟢 local en
`veltylabs/mjosefa-cms/docs/FICHA_CLINICA_DOCUMENTOS_MASTER_PLAN.md`. No publiques.
