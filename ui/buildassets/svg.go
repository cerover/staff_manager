package buildassets

import (
	"github.com/veltylabs/staff_manager/ui"
	"webtyp.com/svg"
	"webtyp.com/svg/sprite"
)

// IconSvg entrega al build el ícono del módulo: solo la referencia llega al navegador.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		sprite.Define(svg.Icon(ui.ID), "0 0 24 24",
			sprite.Path("M12 12a4 4 0 1 0-4-4 4 4 0 0 0 4 4zm0 2c-3.3 0-8 1.7-8 5v1h16v-1c0-3.3-4.7-5-8-5z"),
		),
	)
}
