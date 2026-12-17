package clinical_encounter

import (
	"webtyp.com/document"
	"webtyp.com/lang"
	"webtyp.com/model"
)

const (
	textPrescription lang.Text = "Prescription"
	textRx           lang.Text = "Rx"
)

// DocumentName nombra el mosaico de la receta en la ficha (view.PrintableRecord).
func (v *MedicalHistory) DocumentName() lang.Text { return textPrescription }

// Document es la receta de la atención, armada con la prescripción que el doctor escribió en la ficha (D29): nada se
// escribe dos veces. Toda atención la ofrece; sin prescripción sale con «Rp.» vacío. parent es nil: la ficha es el
// registro en pantalla; las fotos no van en la receta.
func (v *MedicalHistory) Document(parent model.Model, photos []string) *document.Doc {
	b := []document.Block{
		{Kind: document.BlockKindH1, Text: lang.Translate(textPrescription).String(), Align: document.AlignCenter},
		{Kind: document.BlockKindTable, Cols: labelValueCols, Rows: []document.TableRow{
			labelValue(textPatient, v.patientLine()),
			labelValue(textDate, clinicDate(v.AttentionDate)),
		}},
		{Kind: document.BlockKindSpace, SpaceMm: sectionGap},
		{Kind: document.BlockKindText, Text: lang.Translate(textRx).String(), Bold: true},
		{Kind: document.BlockKindText, Text: v.Prescription},
		{Kind: document.BlockKindSpace, SpaceMm: sectionGap * 4},
		{Kind: document.BlockKindText, Text: v.DoctorNameSnapshot, Bold: true, Align: document.AlignCenter},
	}
	return &document.Doc{Keeps: document.FixedCopy, Paper: document.Letter, Blocks: b}
}
