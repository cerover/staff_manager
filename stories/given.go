// Package stories trae lo que las historias de usuario de otros dominios necesitan de staff_manager, hecho por su
// propia pantalla, como lo haría el administrador. Corre con webtyp.com/apptest.
package stories

import (
	staffmanager "github.com/veltylabs/staff_manager"
	"github.com/veltylabs/staff_manager/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/targetlist"
	"webtyp.com/widget"
)

// crudToggle es el botón «+» de la lista (layout/crudview): abre una ficha nueva.
const crudToggle = "cv-crudtoggle"

// clsRow es una fila de la lista de «Personal» (layout/crudview dibuja la lista con targetlist).
var clsRow = targetlist.NameTargetList.Class(targetlist.PartRow)

// Given es lo que las historias de staff_manager necesitan de otros dominios, armado por la app.
type Given struct {
	SetUpAdmin      func(ses *apptest.Session)
	AddSpecialty    func(admin *apptest.Session, prefix, name string)
	AddService      func(admin *apptest.Session, sku, name, price string)
	EnableForStaff  func(admin *apptest.Session, service, durationMin string)
	OpenBooking     func(admin *apptest.Session)
	PickSpecialty   func(admin *apptest.Session, specialty string)
	PickServiceChip func(admin *apptest.Session, service string)
	// PrepareRoom deja el mapa con un box y un PC de este equipo (abre antes el día: una instalación nueva no tiene horario).
	PrepareRoom              func(admin *apptest.Session)
	ExpectOccupantOffered    func(admin *apptest.Session, name string)
	ExpectOccupantNotOffered func(admin *apptest.Session, name string)
	AssignRoomShift          func(admin *apptest.Session, name string)
	// ExpectSignInWorks abre una sesión nueva, escribe rut en la entrada y comprueba que entra.
	ExpectSignInWorks func(app *apptest.RunningApp, rut string)
}

// All son las historias de usuario del módulo de personal.
var All = apptest.Stories[Given]{
	CreateProfessionalAppearsInBooking,
	InactiveProfessionalCannotSignIn,
}

// AddProfessional agrega un profesional activo en «Personal» con su RUT y su nombre, sin rol de permisos, desde la
// sesión del administrador, y espera a verlo en la lista.
func AddProfessional(admin *apptest.Session, rut, name string) {
	AddProfessionalWithSpecialty(admin, rut, name, "")
}

// AddProfessionalWithSpecialty agrega un profesional activo en «Personal» con RUT, nombre y especialidad opcional.
func AddProfessionalWithSpecialty(admin *apptest.Session, rut, name, specialty string) {
	addProfessional(admin, rut, name, specialty, true)
}

// addProfessional agrega un profesional en «Personal»; active marca «Activo» (sin marcarla nace inactivo).
func addProfessional(admin *apptest.Session, rut, name, specialty string, active bool) {
	admin.OpenScreen(ui.ID)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open) // la ficha nueva ya está dibujada
	admin.FillField(staffmanager.StaffMember_.Rut, rut)
	if active {
		admin.Check(staffmanager.StaffMember_.IsActive)
	}
	if specialty != "" {
		admin.FillField(staffmanager.StaffMember_.Specialty, specialty)
	}
	admin.FillField(staffmanager.StaffMember_.Name, name)
	admin.ExpectPageText(name)
	admin.FindButton(crudToggle).Click() // cierra la ficha recién editada para dejar «+» listo si se agrega otro
}

// AddInactiveProfessional agrega un profesional en «Personal» sin marcar «Activo», como cuando el administrador
// todavía no lo habilita.
func AddInactiveProfessional(admin *apptest.Session, rut, name, specialty string) {
	addProfessional(admin, rut, name, specialty, false)
}

// ActivateProfessional marca «Activo» al profesional llamado name en «Personal», desde la sesión del administrador.
func ActivateProfessional(admin *apptest.Session, name string) {
	admin.OpenScreen(ui.ID)
	admin.Find(clsRow).WithText(name).Click()
	admin.FindField(staffmanager.StaffMember_.Name).ExpectValue(name) // la ficha de esa persona quedó abierta
	admin.Check(staffmanager.StaffMember_.IsActive)
}

// DeactivateProfessional quita la marca «Activo» del profesional llamado name en «Personal», desde la sesión del
// administrador, como cuando alguien deja de trabajar en la clínica.
func DeactivateProfessional(admin *apptest.Session, name string) {
	admin.OpenScreen(ui.ID)
	admin.Find(clsRow).WithText(name).Click()
	admin.FindField(staffmanager.StaffMember_.Name).ExpectValue(name) // la ficha de esa persona quedó abierta
	admin.Uncheck(staffmanager.StaffMember_.IsActive)
}
