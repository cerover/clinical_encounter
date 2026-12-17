package clinical_encounter

import (
	"webtyp.com/document"
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/model"
)

// Textos del informe impreso (claves en inglés, traducidas en lang.json). Los de cada campo son las mismas claves
// de su etiqueta en el formulario (en minúscula): el informe los imprime con mayúscula inicial (heading).
const (
	textPanendoscopy  lang.Text = "Panendoscopy"
	textReport        lang.Text = "Report"
	textPatient       lang.Text = "Patient"
	textDate          lang.Text = "Date"
	textYears         lang.Text = "years"
	textProcedure     lang.Text = "Procedure"
	textReferredBy    lang.Text = "referred by"
	textIndication    lang.Text = "indication"
	textPremedication lang.Text = "premedication"
	textDescription   lang.Text = "Description"
	textEsophagus     lang.Text = "esophagus"
	textStomach       lang.Text = "stomach"
	textPylorus       lang.Text = "pylorus"
	textDuodenum      lang.Text = "duodenum"
	textUreaseTest    lang.Text = "urease test"
	textBiopsy        lang.Text = "biopsy"
	textYes           lang.Text = "yes"
	textNo            lang.Text = "no"
	textConclusion    lang.Text = "conclusion"
	textImagesAnnex   lang.Text = "Images annex"
)

// Texto con el que parte cada órgano: el examen normal que el doctor corrige. Es el mismo de Pa100T
// (module_patientcare/back-doc-prefilling.go).
const (
	templateEsophagus = "Calibre, peristalsis y distensibilidad conservada. Mucosa endoscópicamente normal. Unión esofagogástrica a  cms de la arcada dentaria superior, coincide con impronta diafragmática."
	templateStomach   = "Peristalsis y distensibilidad conservada. Fundus, cuerpo y antro: mucosa endoscópicamente normal."
	templatePylorus   = "Céntrico y permeable."
	templateDuodenum  = "Peristalsis y distensibilidad conservada. Bulbo y 2da porción: mucosa de aspecto endoscópico normal."
)

// FirstPagePhotos es cuántas fotos van en la primera hoja: las 10 de la norma ESGE más 2 hallazgos. Desde la 13
// van en una hoja «Anexo de imágenes», al mismo tamaño.
const FirstPagePhotos = 12

// Medidas del informe, en mm.
const sectionGap = 3

// labelValueCols son las columnas de las filas «etiqueta: valor».
var labelValueCols = []document.TableCol{{Width: "30%"}, {Width: "70%"}}

// PhotoColumns dice en cuántas columnas se ordenan n fotos, para que pocas fotos se vean grandes y muchas quepan:
// 1–2 fotos → 2 columnas, 3–6 → 3, 7 o más → 4.
//
//	clinical_encounter.PhotoColumns(5) // 3
func PhotoColumns(n int) int {
	switch {
	case n <= 2:
		return 2
	case n <= 6:
		return 3
	default:
		return 4
	}
}

// StartFrom completa lo que el informe nuevo trae vacío desde su ficha (model.StartsFromParent): la indicación (el
// motivo de la ficha, que es el servicio reservado) y el texto normal de cada órgano, para que el doctor solo corrija lo
// que encontró. La pantalla lo muestra así antes de guardar nada y la regla de crear llama a este mismo método.
//
//	r.StartFrom(&MedicalHistory{Reason: "Panendoscopía"}) // r.Indication == "Panendoscopía", órganos normales
func (r *EndoscopyReport) StartFrom(parent model.Model) {
	if v, ok := parent.(*MedicalHistory); ok && r.Indication == "" {
		r.Indication = v.Reason
	}
	for _, f := range []struct {
		value    *string
		template string
	}{{&r.Esophagus, templateEsophagus}, {&r.Stomach, templateStomach}, {&r.Pylorus, templatePylorus}, {&r.Duodenum, templateDuodenum}} {
		if *f.value == "" {
			*f.value = f.template
		}
	}
}

// ShowsChild dice qué hijas muestra esta ficha (model.ChildChooser): el informe de panendoscopía solo la ficha de
// ese formulario; las adendas solo la ficha completada (D28); los adjuntos, todas.
//
//	h.ShowsChild(model.Child{Definition: &AddendumModel}) // true si h.Status == StatusCompleted
func (h *MedicalHistory) ShowsChild(c model.Child) bool {
	switch c.Definition {
	case &EndoscopyReportModel:
		return h.FormKind == FormPanendoscopy
	case &AddendumModel:
		return h.Status == StatusCompleted
	}
	return true
}

// Document describe el informe impreso (view.PrintableRecord): paciente, procedimiento, hasta FirstPagePhotos fotos,
// descripción por órgano, conclusión y firma; desde la foto 13, una hoja «Anexo de imágenes». parent es la ficha;
// photos son las rutas de sus fotos en el orden en que se tomaron. El diseño de la clínica (logo, unidad, pie) lo
// pone la aplicación (document.Letterhead), nunca este módulo.
//
//	doc := report.Document(visit, []string{"visit-42/1.jpg", "visit-42/2.jpg"})
//
// DocumentName nombra el mosaico del informe en la ficha (view.PrintableRecord).
func (r *EndoscopyReport) DocumentName() lang.Text { return textReport }

func (r *EndoscopyReport) Document(parent model.Model, photos []string) *document.Doc {
	v, ok := parent.(*MedicalHistory)
	if !ok {
		return nil
	}
	patient := v.patientLine()
	b := []document.Block{
		{Kind: document.BlockKindH1, Text: lang.Translate(textPanendoscopy).String(), Align: document.AlignCenter},
		{Kind: document.BlockKindTable, Cols: labelValueCols, Rows: []document.TableRow{
			labelValue(textPatient, patient),
			labelValue(textDate, clinicDate(v.AttentionDate)),
		}},
		{Kind: document.BlockKindSpace, SpaceMm: sectionGap},
		{Kind: document.BlockKindH3, Text: lang.Translate(textProcedure).String()},
		{Kind: document.BlockKindTable, Cols: labelValueCols, Rows: []document.TableRow{
			labelValue(textReferredBy, r.ReferredBy),
			labelValue(textIndication, r.Indication),
			labelValue(textPremedication, r.Premedication),
			labelValue(textUreaseTest, yesNo(r.UreaseTest)),
			labelValue(textBiopsy, yesNo(r.Biopsy)),
		}},
	}
	first, annex := photos, []string(nil)
	if len(photos) > FirstPagePhotos {
		first, annex = photos[:FirstPagePhotos], photos[FirstPagePhotos:]
	}
	b = appendGrid(b, first, PhotoColumns(len(first)))
	b = append(b, document.Block{Kind: document.BlockKindH2, Text: lang.Translate(textDescription).String()})
	for _, organ := range []struct {
		name lang.Text
		text string
	}{{textEsophagus, r.Esophagus}, {textStomach, r.Stomach}, {textPylorus, r.Pylorus}, {textDuodenum, r.Duodenum}} {
		b = append(b,
			document.Block{Kind: document.BlockKindText, Text: heading(organ.name), Bold: true},
			document.Block{Kind: document.BlockKindText, Text: organ.text})
	}
	b = append(b,
		document.Block{Kind: document.BlockKindH2, Text: heading(textConclusion)},
		document.Block{Kind: document.BlockKindText, Text: r.Conclusion},
		document.Block{Kind: document.BlockKindSpace, SpaceMm: sectionGap * 4},
		document.Block{Kind: document.BlockKindText, Text: v.DoctorNameSnapshot, Bold: true, Align: document.AlignCenter},
	)
	if len(annex) > 0 {
		b = append(b,
			document.Block{Kind: document.BlockKindPage},
			document.Block{Kind: document.BlockKindH2, Text: lang.Translate(textImagesAnnex).String()},
		)
		b = appendGrid(b, annex, PhotoColumns(len(first)))
	}
	return &document.Doc{Keeps: document.FixedCopy, Paper: document.Letter, Blocks: b}
}

// patientLine es el paciente como lo leen los documentos: «Juan Pérez, 12.345.678-9, 68 años».
func (v *MedicalHistory) patientLine() string {
	patient := v.PatientNameSnapshot
	if v.PatientRutSnapshot != "" {
		patient += ", " + v.PatientRutSnapshot
	}
	if v.PatientAgeSnapshot > 0 {
		patient += fmt.Sprintf(", %d %s", v.PatientAgeSnapshot, lang.Translate(textYears).String())
	}
	return patient
}

// clinicDate escribe un día AAAA-MM-DD como lo lee la clínica: DD-MM-AAAA ("" si no lo trae).
func clinicDate(day string) string {
	if len(day) != 10 {
		return day
	}
	return day[8:10] + "-" + day[5:7] + "-" + day[0:4]
}

// appendGrid agrega la grilla de fotos; sin fotos no agrega nada.
func appendGrid(b []document.Block, photos []string, columns int) []document.Block {
	if len(photos) == 0 {
		return b
	}
	refs := make([]document.ImageRef, len(photos))
	for i, p := range photos {
		refs[i] = document.ImageRef{Path: p}
	}
	return append(b, document.Block{Kind: document.BlockKindImageGrid, Columns: int64(columns), Images: refs})
}

func labelValue(label lang.Text, value string) document.TableRow {
	return document.TableRow{Cells: []document.TableCell{{Text: heading(label), Bold: true}, {Text: value}}}
}

// heading es el texto traducido con mayúscula inicial: «biopsy» → «Biopsia».
func heading(t lang.Text) string {
	return fmt.Convert(lang.Translate(t).String()).Capitalize().String()
}

func yesNo(b bool) string {
	if b {
		return lang.Translate(textYes).String()
	}
	return lang.Translate(textNo).String()
}
