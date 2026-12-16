package tests

import (
	"testing"

	"github.com/veltylabs/staff_manager/ui/buildassets"
)

// El alta rápida de profesionales trae su hoja de estilos: sin ella sus campos salían en una sola línea.
func TestProfessionalForm_HasItsStylesheet(t *testing.T) {
	if buildassets.RenderCSS() == nil {
		t.Fatal("buildassets.RenderCSS() = nil")
	}
}
