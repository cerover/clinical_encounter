package tests

import (
	"testing"

	clinicalencounter "github.com/cerover/clinical_encounter"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

type fakeCaller struct {
	reply func(op router.Operation, into model.Decodable)
}

func (f *fakeCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	if f.reply != nil {
		f.reply(op, into)
	}
	if done != nil {
		done(nil)
	}
}

func (f *fakeCaller) Dispatch(op router.Operation, args model.Encodable) {}

var _ router.Caller = (*fakeCaller)(nil)

func TestView_ListPopulatesItems(t *testing.T) {
	caller := &fakeCaller{
		reply: func(op router.Operation, into model.Decodable) {
			if op.Entity != "medical_history" || op.Action != model.Read {
				return
			}
			list := into.(*clinicalencounter.MedicalHistoryList)
			rec := list.Append().(*clinicalencounter.MedicalHistory)
			rec.Id, rec.Reason, rec.Status = "mh_1", "Control", clinicalencounter.StatusCompleted
		},
	}
	p := clinicalencounter.NewView(view.NewRecords().Caller(caller))
	var rerr error
	p.Search("", func(err error) { rerr = err })
	if rerr != nil {
		t.Fatalf("Reload: %v", rerr)
	}
	items := p.Items()
	if len(items) != 1 || items[0].ID != "mh_1" || items[0].Label != "Control" {
		t.Fatalf("unexpected items: %+v", items)
	}
	// MedicalHistory permite Create (el doctor crea la ficha desde la pantalla): la vista ofrece Saver.
	if _, ok := p.(view.Saver); !ok {
		t.Error("expected Saver capability: MedicalHistory.Allow() includes Create")
	}
	if _, ok := p.(view.Deleter); ok {
		t.Error("expected no Deleter capability (no WithDeleteOp by design)")
	}
}
