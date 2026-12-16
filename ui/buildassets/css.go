package buildassets

import (
	"github.com/veltylabs/staff_manager/ui"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS es la hoja del alta rápida: un campo por fila con su etiqueta arriba (ui-consistency), el rechazo del
// servidor en color de peligro y el botón de guardar como acción principal.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.ProfessionalForm{}).
		Root(widgetstyle.Stack(widgetstyle.Space3)).
		Part(ui.PartField, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartInput, widgetstyle.As(widgetstyle.Field), widgetstyle.ControlBox(), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(ui.PartMessage, widgetstyle.Glyph(widgetstyle.Danger), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartSubmit, widgetstyle.Button(widgetstyle.Primary)).
		Stylesheet()
}
