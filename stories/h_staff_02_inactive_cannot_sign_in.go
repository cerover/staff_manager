package stories

import "webtyp.com/apptest"

// InactiveProfessionalCannotSignIn: un profesional creado sin «Activo» no se ofrece para darle box ni entrar hasta activarlo.
var InactiveProfessionalCannotSignIn = apptest.Story[Given]{
	ID:   "H-STAFF-02",
	Says: "Un profesional creado sin «Activo» no se ofrece para darle box ni entrar hasta activarlo",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		g.AddSpecialty(admin, "md", "Medicina general")
		AddProfessionalWithSpecialty(admin, "33333333-3", "Dr. Luis Soto", "Medicina general")
		AddInactiveProfessional(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
		g.PrepareRoom(admin)
		g.ExpectOccupantOffered(admin, "Dr. Luis Soto") // la lista cargó: sin esto, «no aparece» pasaría siempre
		g.ExpectOccupantNotOffered(admin, "Dra. Ana Rojas")

		ActivateProfessional(admin, "Dra. Ana Rojas")
		g.AssignRoomShift(admin, "Dra. Ana Rojas")
		g.ExpectSignInWorks(app, "12345678-5")
	},
}
