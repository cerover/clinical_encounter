package migrate_test

import (
	"testing"
	"webtyp.com/storage"
	"webtyp.com/storage/mem"

	"github.com/veltylabs/clinical_encounter/migrate"
	"webtyp.com/ddl"
	"webtyp.com/model"
)

// dummyExecer registra cada sentencia DDL y lee a través de mem: ddl reconstruye text_search leyendo filas.
type dummyExecer struct {
	storage.Conn
	calls []string
}

func (d *dummyExecer) Exec(query string, args ...any) (storage.Result, error) {
	d.calls = append(d.calls, query)
	return storage.Affected(0), nil
}

type dummyCompiler struct{}

func (d *dummyCompiler) CompileDDL(stmt ddl.Stmt, m model.Model) (string, []any, error) {
	if stmt.Table == "text_search_state" { // tabla propia de ddl, no de este repo
		return "", nil, nil
	}
	return stmt.Table, nil, nil
}

func TestMigrate_CreatesMedicalHistoryTable(t *testing.T) {
	execer := &dummyExecer{Conn: mem.New()}
	if err := migrate.Migrate(execer, &dummyCompiler{}); err != nil {
		t.Fatalf("Migrate returned error: %v", err)
	}
	hasMedicalHistory := false
	hasEncounterSupply := false
	for _, call := range execer.calls {
		if call == "medical_history" {
			hasMedicalHistory = true
		}
		if call == "encounter_supply" {
			hasEncounterSupply = true
		}
	}
	if !hasMedicalHistory || !hasEncounterSupply {
		t.Errorf("got %d Exec calls, tables: %v, want medical_history and encounter_supply", len(execer.calls), execer.calls)
	}
}

// El informe se crea después de la ficha a la que apunta su clave foránea; el formulario por servicio también existe.
func TestMigrate_CreatesReportAfterMedicalHistory(t *testing.T) {
	execer := &dummyExecer{Conn: mem.New()}
	if err := migrate.Migrate(execer, &dummyCompiler{}); err != nil {
		t.Fatalf("Migrate returned error: %v", err)
	}
	at := func(table string) int {
		for i, call := range execer.calls {
			if call == table {
				return i
			}
		}
		return -1
	}
	history, report, addendum, forms := at("medical_history"), at("endoscopy_report"), at("addendum"), at("service_form")
	if history < 0 || report < 0 || addendum < 0 || forms < 0 || report < history || addendum < history {
		t.Fatalf("want medical_history before endoscopy_report and addendum, and service_form; got %v", execer.calls)
	}
}
