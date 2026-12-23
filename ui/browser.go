package ui

import (
	staffmanager "github.com/cerover/staff_manager"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"
)

const descStaff lang.Text = "The clinic's staff: profiles, contact details and professional credentials."

// Screens declara las pantallas que este módulo ofrece al menú de la app.
func Screens(d view.BrowserDeps) []view.Screen {
	caller := d.Caller
	return []view.Screen{
		{
			ID:         ID,
			Label:      Label,
			Icon:       ID,
			Permission: model.ResourceOf(&staffmanager.StaffMemberModel),
			// Un profesional nuevo nace activo, también cuando otra pantalla abre este formulario (BrowserDeps.OpenForm,
			// p. ej. «+ Agregar profesional» del mapa de ocupación).
			Presenter: staffmanager.NewView(caller, view.WithDescription(descStaff),
				view.WithNewRecord(func() view.Record { return &staffmanager.StaffMember{IsActive: true} })),
		},
	}
}
