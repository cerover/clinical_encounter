package tests

import (
	"strings"
	"testing"

	clinicalencounter "github.com/cerover/clinical_encounter"
	"webtyp.com/crud"
	"webtyp.com/document"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
)

// panendoscopyService es el servicio que la clínica configuró para abrir el informe de panendoscopía.
const panendoscopyService = "svc-panendoscopia"

type panendoscopyServices struct{}

func (panendoscopyServices) ServiceCard(tenantId, serviceId string) (string, float64, string, bool, error) {
	if serviceId == panendoscopyService {
		return "Panendoscopía", 0, "", true, nil
	}
	return "Consulta", 0, "", true, nil
}

func (panendoscopyServices) ServiceOptions(tenantID string) ([]fmt.KeyValue, error) {
	return []fmt.KeyValue{{Key: panendoscopyService, Value: "Panendoscopía"}}, nil
}

func op(entity string, action model.Action) router.Operation {
	return router.Operation{Module: clinicalencounter.ModelName, Entity: entity, Action: action}
}

// call ejecuta la operación como el doctor d1 (sin agenda: no es SeesOwnRecords) y responde el error.
func call(m *clinicalencounter.Module, o router.Operation, args model.Encodable, into model.Decodable) error {
	var callErr error
	crud.LoopbackActingAs(nil, "d1", m).Call(o, args, into, func(err error) { callErr = err })
	return callErr
}

// clinicWithPanendoscopy arma el módulo con el servicio de panendoscopía configurado en service_form.
func clinicWithPanendoscopy(t *testing.T) *clinicalencounter.Module {
	t.Helper()
	m, err := clinicalencounter.New(orm.New(mem.New()), clinicalencounter.Deps{TenantID: "t1", Zone: clinicZone, IDs: &testIDGen{}, Services: panendoscopyServices{}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	row := &clinicalencounter.ServiceForm{ServiceId: panendoscopyService, FormKind: clinicalencounter.FormPanendoscopy}
	if err := call(m, op("service_form", model.Create), &crud.CreateArgs{Records: []model.Model{row}}, nil); err != nil {
		t.Fatalf("configurar service_form: %v", err)
	}
	return m
}

// openVisit crea, por la operación de la pantalla, una ficha de la reserva del servicio serviceID.
func openVisit(t *testing.T, m *clinicalencounter.Module, id, serviceID, reason string) *clinicalencounter.MedicalHistory {
	t.Helper()
	rec := &clinicalencounter.MedicalHistory{Id: id, PatientId: "p1", DoctorId: "d1", ServiceId: serviceID, Reason: reason, Status: clinicalencounter.StatusCreated,
		PatientNameSnapshot: "Juan Pérez", PatientRutSnapshot: "12.345.678-9", PatientAgeSnapshot: 68, DoctorNameSnapshot: "Dr. Rojas"}
	var saved clinicalencounter.MedicalHistory
	if err := call(m, op("medical_history", model.Create), &crud.CreateArgs{Records: []model.Model{rec}}, &saved); err != nil {
		t.Fatalf("crear la ficha: %v", err)
	}
	v, err := m.GetVisit("t1", id)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// startReport crea el informe de la ficha como lo hace la pantalla: vacío, con su id (el formulario lo da) y la ficha.
func startReport(m *clinicalencounter.Module, visitID string) (clinicalencounter.EndoscopyReport, error) {
	var saved clinicalencounter.EndoscopyReport
	err := call(m, op("endoscopy_report", model.Create),
		&crud.CreateArgs{Records: []model.Model{&clinicalencounter.EndoscopyReport{Id: "r-" + visitID, MedicalHistoryId: visitID}}}, &saved)
	return saved, err
}

// La reserva de Panendoscopía abre el informe aunque sea el mismo gastroenterólogo que atiende consultas: el
// formulario lo decide el servicio (service_form), nunca el navegador.
func TestFormKind_TheBookedServiceChoosesTheForm(t *testing.T) {
	m := clinicWithPanendoscopy(t)
	procedure := openVisit(t, m, "v1", panendoscopyService, "Panendoscopía")
	if procedure.FormKind != clinicalencounter.FormPanendoscopy || procedure.AttentionDate == "" {
		t.Fatalf("la panendoscopía abre su informe y guarda el día de la atención, got %q / %q", procedure.FormKind, procedure.AttentionDate)
	}
	consult := openVisit(t, m, "v2", "svc-consulta", "control")
	if consult.FormKind != clinicalencounter.FormConsultation {
		t.Fatalf("un servicio sin fila abre la consulta, got %q", consult.FormKind)
	}
	report := model.Child{Definition: &clinicalencounter.EndoscopyReportModel, ParentField: "medical_history_id"}
	if !procedure.ShowsChild(report) || consult.ShowsChild(report) {
		t.Fatal("solo la ficha de panendoscopía muestra el informe")
	}
	if !consult.ShowsChild(model.Child{Definition: &clinicalencounter.AttachmentModel}) {
		t.Fatal("toda ficha muestra sus adjuntos")
	}
}

// service_form solo acepta los formularios que existen.
func TestFormKind_UnknownFormIsRefused(t *testing.T) {
	m := clinicWithPanendoscopy(t)
	row := &clinicalencounter.ServiceForm{ServiceId: "svc-x", FormKind: "colonoscopy"}
	err := call(m, op("service_form", model.Create), &crud.CreateArgs{Records: []model.Model{row}}, nil)
	if err == nil || !strings.Contains(err.Error(), clinicalencounter.ErrUnknownForm.Error()) {
		t.Fatalf("want ErrUnknownForm, got %v", err)
	}
}

// El informe nuevo parte con el servicio como indicación y el examen normal de cada órgano: el doctor solo corrige
// lo que encontró.
func TestEndoscopyReport_StartsWithTheNormalExam(t *testing.T) {
	m := clinicWithPanendoscopy(t)
	openVisit(t, m, "v1", panendoscopyService, "Panendoscopía")
	r, err := startReport(m, "v1")
	if err != nil {
		t.Fatalf("crear el informe: %v", err)
	}
	if r.Indication != "Panendoscopía" || r.Pylorus != "Céntrico y permeable." || r.Esophagus == "" || r.Stomach == "" || r.Duodenum == "" {
		t.Fatalf("el informe debe partir con la indicación y el examen normal, got %+v", r)
	}
}

// Con la ficha cerrada el informe ya no cambia (D15: lo que el paciente se llevó es lo que queda).
func TestEndoscopyReport_ClosedVisitRefusesChanges(t *testing.T) {
	m := clinicWithPanendoscopy(t)
	openVisit(t, m, "v1", panendoscopyService, "Panendoscopía")
	r, err := startReport(m, "v1")
	if err != nil {
		t.Fatal(err)
	}
	closeVisit := &crud.UpdateArgs{IDs: []string{"v1"}, Fields: []string{"status"}, Record: &clinicalencounter.MedicalHistory{Status: clinicalencounter.StatusCompleted}}
	if err := call(m, op("medical_history", model.Update), closeVisit, nil); err != nil {
		t.Fatalf("cerrar la ficha: %v", err)
	}
	fix := &crud.UpdateArgs{IDs: []string{r.Id}, Fields: []string{"conclusion"}, Record: &clinicalencounter.EndoscopyReport{Conclusion: "tarde"}}
	if err := call(m, op("endoscopy_report", model.Update), fix, nil); err == nil || !strings.Contains(err.Error(), clinicalencounter.ErrVisitClosedAddAddendum.Error()) {
		t.Fatalf("una ficha cerrada debe rechazar el cambio con ErrVisitClosedAddAddendum, got %v", err)
	}
}

// El informe se lee siempre de una ficha, nunca todos.
func TestEndoscopyReport_ReadNeedsAVisit(t *testing.T) {
	m := clinicWithPanendoscopy(t)
	var rows clinicalencounter.EndoscopyReportList
	err := call(m, op("endoscopy_report", model.Read), &crud.ReadArgs{Filter: &clinicalencounter.EndoscopyReport{}}, &rows)
	if err == nil || !strings.Contains(err.Error(), clinicalencounter.ErrNeedsVisit.Error()) {
		t.Fatalf("want ErrNeedsVisit, got %v", err)
	}
}

func photos(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "v1/" + string(rune('a'+i)) + ".jpg"
	}
	return out
}

// grids devuelve los bloques image_grid del documento, en orden.
func grids(doc *document.Doc) []document.Block {
	var out []document.Block
	for _, b := range doc.Blocks {
		if b.Kind == document.BlockKindImageGrid {
			out = append(out, b)
		}
	}
	return out
}

func hasPageBreak(doc *document.Doc) bool {
	for _, b := range doc.Blocks {
		if b.Kind == document.BlockKindPage {
			return true
		}
	}
	return false
}

func visitForDocument() *clinicalencounter.MedicalHistory {
	return &clinicalencounter.MedicalHistory{PatientNameSnapshot: "Juan Pérez", PatientRutSnapshot: "12.345.678-9",
		PatientAgeSnapshot: 68, AttentionDate: "2026-12-08", DoctorNameSnapshot: "Dr. Rojas"}
}

func TestPhotoColumns_ByCount(t *testing.T) {
	cases := []struct{ photos, columns int }{{1, 2}, {2, 2}, {3, 3}, {6, 3}, {7, 4}, {12, 4}, {20, 4}}
	for _, c := range cases {
		if got := clinicalencounter.PhotoColumns(c.photos); got != c.columns {
			t.Errorf("PhotoColumns(%d) = %d, want %d", c.photos, got, c.columns)
		}
	}
}

// Doce fotos caben en la primera hoja, en 4 columnas.
func TestDocument_TwelvePhotosStayOnTheFirstPage(t *testing.T) {
	doc := (&clinicalencounter.EndoscopyReport{}).Document(visitForDocument(), photos(12))
	g := grids(doc)
	if len(g) != 1 || len(g[0].Images) != 12 || g[0].Columns != 4 {
		t.Fatalf("grids = %+v, want one grid of 12 photos in 4 columns", g)
	}
	if hasPageBreak(doc) {
		t.Fatal("12 fotos hicieron una segunda hoja")
	}
}

// Desde la foto 13 van a la hoja «Anexo de imágenes», al mismo tamaño que las de la primera.
func TestDocument_ThirteenthPhotoGoesToTheAnnex(t *testing.T) {
	doc := (&clinicalencounter.EndoscopyReport{}).Document(visitForDocument(), photos(13))
	g := grids(doc)
	if len(g) != 2 || len(g[0].Images) != 12 || len(g[1].Images) != 1 || g[1].Columns != g[0].Columns {
		t.Fatalf("grids = %+v, want 12 on the first page and 1 in the annex at the same size", g)
	}
	if !hasPageBreak(doc) {
		t.Fatal("el anexo debe empezar en una hoja nueva")
	}
}

// El ✓ de ureasa sale del dato (en Pa100T se dibujaba siempre); la ficha da paciente, edad, fecha y firma; el
// documento no trae el diseño de la clínica (lo pone la aplicación).
func TestDocument_ReadsTheVisitAndTheData(t *testing.T) {
	r := &clinicalencounter.EndoscopyReport{Indication: "Dispepsia", UreaseTest: false, Biopsy: true}
	doc := r.Document(visitForDocument(), nil)
	text := docText(doc)
	for _, want := range []string{"Juan Pérez, 12.345.678-9, 68", "08-12-2026", "Dispepsia", "Dr. Rojas"} {
		if !strings.Contains(text, want) {
			t.Errorf("el informe debe decir %q, got %s", want, text)
		}
	}
	if doc.HeaderImage != "" || doc.HeaderRight != "" || doc.FooterCenter != "" {
		t.Error("el diseño de la clínica lo pone la aplicación, no el módulo")
	}
	if doc.Keeps != document.FixedCopy || doc.Paper != document.Letter {
		t.Errorf("el informe es una copia fija en hoja carta, got %s / %s", doc.Keeps, doc.Paper)
	}
	if len(grids(doc)) != 0 {
		t.Error("sin fotos no hay grilla")
	}
}

// docText es todo el texto del documento, separado por «|».
func docText(doc *document.Doc) string {
	text := ""
	for _, b := range doc.Blocks {
		text += b.Text + "|"
		for _, row := range b.Rows {
			for _, c := range row.Cells {
				text += c.Text + "|"
			}
		}
	}
	return text
}

// La receta sale de la prescripción de la ficha (D29: nada se escribe dos veces), con paciente, fecha y firma; sin
// fotos ni diseño de la clínica.
func TestPrescription_ReadsThePrescriptionOfTheVisit(t *testing.T) {
	v := visitForDocument()
	v.Prescription = "Omeprazol 20 mg cada 12 horas por 30 días"
	doc := v.Document(nil, photos(3))
	text := docText(doc)
	for _, want := range []string{"Juan Pérez, 12.345.678-9, 68", "08-12-2026", "Omeprazol 20 mg cada 12 horas por 30 días", "Dr. Rojas"} {
		if !strings.Contains(text, want) {
			t.Errorf("la receta debe decir %q, got %s", want, text)
		}
	}
	if len(grids(doc)) != 0 {
		t.Error("las fotos no van en la receta")
	}
	if doc.HeaderImage != "" || doc.Keeps != document.FixedCopy || doc.Paper != document.Letter {
		t.Errorf("copia fija en hoja carta, sin diseño de la clínica: got %q %s %s", doc.HeaderImage, doc.Keeps, doc.Paper)
	}
}

func TestServiceChoiceListsCatalogServices(t *testing.T) {
	m := clinicWithPanendoscopy(t)
	var rows clinicalencounter.ServiceChoiceList
	if err := call(m, op("service_choice", model.Read), &crud.ReadArgs{Filter: &clinicalencounter.ServiceChoice{}}, &rows); err != nil {
		t.Fatalf("read service_choice: %v", err)
	}
	if len(rows) != 1 || rows[0].Id != panendoscopyService || rows[0].Name != "Panendoscopía" {
		t.Fatalf("got %+v, want [{Id: %s, Name: Panendoscopía}]", rows, panendoscopyService)
	}
}

func TestServiceFormKeepsServiceName(t *testing.T) {
	m := clinicWithPanendoscopy(t)
	var rows clinicalencounter.ServiceFormList
	if err := call(m, op("service_form", model.Read), &crud.ReadArgs{Filter: &clinicalencounter.ServiceForm{}}, &rows); err != nil {
		t.Fatalf("read service_form: %v", err)
	}
	if len(rows) != 1 || rows[0].ServiceName != "Panendoscopía" {
		t.Fatalf("got %+v, want ServiceName Panendoscopía", rows)
	}
}

func TestServiceFormOneRowPerService(t *testing.T) {
	m := clinicWithPanendoscopy(t)
	dup := &clinicalencounter.ServiceForm{ServiceId: panendoscopyService, FormKind: clinicalencounter.FormConsultation}
	if err := call(m, op("service_form", model.Create), &crud.CreateArgs{Records: []model.Model{dup}}, nil); err == nil {
		t.Fatal("want error creating a second row for the same service, got nil")
	}
}

// Una ficha de consulta no muestra el informe de panendoscopía: crearlo ahí lo guardaría sin que nadie lo vea.
func TestEndoscopyReport_ConsultationRefusesIt(t *testing.T) {
	m := clinicWithPanendoscopy(t)
	openVisit(t, m, "v1", "svc-consulta", "Control")
	if _, err := startReport(m, "v1"); err == nil {
		t.Fatal("el informe se guardó bajo una consulta: quedaría invisible")
	}
	if r, err := m.ReportOf("v1"); err != nil || r != nil {
		t.Errorf("ReportOf = %v, %v; want nada guardado", r, err)
	}
}
