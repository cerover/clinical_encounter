//go:build wasm

package tests

import (
	"testing"

	ceseed "github.com/veltylabs/clinical_encounter/seed"
	"webtyp.com/layout/app/demotest"
)

// Cada caso de la demo (medicina general, box de gastroscopía, recepción) abre y muestra sus pantallas en el navegador.
func TestDemo_EveryCaseOpens(t *testing.T) {
	demotest.EveryCase(t, ceseed.Demo)
}
