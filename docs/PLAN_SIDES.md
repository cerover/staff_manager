---
PLAN: "refactor(sides): eliminar etiquetas wasm/!wasm de staff_manager"
EXECUTOR: local
REVIEWER: none
---

> Leer `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> **Flujo local-agents:** al pasar la verificación, anota el resultado en tu `webtyp/docs/EXEC_<nombre>.md` (nunca en el master). Commit solo cuando el planificador escriba `Revisado: commit`. Nunca `git stash`, `git reset`, `git restore`, `git checkout -- <archivo>`, `gopush` ni `git push`.

# Eliminar etiquetas `wasm`/`!wasm` en `staff_manager`

Master: `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` (Paso 7).
Regla: skill `project-layout` («Sides: by folder and imports, never by tags»).

## Archivos con etiqueta `wasm`/`!wasm` (`grep '^//go:build.*wasm'`)

| Archivo | Etiqueta actual | Destino | Motivo |
|---|---|---|---|
| `seed/demo.go` | `//go:build wasm` | Borrar etiqueta | Imports isomórficos; compila en ambos lados. |
| `ui/svg.go` | `//go:build !wasm` | Mover a `ui/buildassets/svg.go` y borrar `ui/svg.go` | Importa `webtyp.com/svg/sprite`; solo corre mientras `sitec` construye. |
| `ui/css.go` | `//go:build !wasm` | Mover a `ui/buildassets/css.go` y borrar `ui/css.go` | Importa `webtyp.com/css` y `webtyp.com/widgetstyle`; solo corre mientras `sitec` construye. |
| `tests/ui_css_test.go` | `//go:build !wasm` | Borrar etiqueta y llamar `buildassets.RenderCSS()` | Compila en ambos lados; prueba la hoja movida a `ui/buildassets`. |
| `stories/given.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `stories/h_staff_01_create_with_specialty.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `tests/demo_test.go` | `//go:build wasm` | Mantener `//go:build wasm` | Llama a `demotest.EveryCase` (`webtyp.com/layout/app/demotest` importa `syscall/js`); `gotest` lo ejecuta en la pasada `wasm`. |

## Etapas

### Etapa 1 — Quitar etiquetas en `seed/` y `stories/`
1. Quitar `//go:build wasm` (y la línea en blanco siguiente) de `seed/demo.go`.
2. Quitar `//go:build !wasm` (y la línea en blanco siguiente) de `stories/given.go` y `stories/h_staff_01_create_with_specialty.go`.

### Etapa 2 — Mover `ui/svg.go` y `ui/css.go` a `ui/buildassets/`
1. Crear `ui/buildassets/svg.go`:
   ```go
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
   ```
2. Crear `ui/buildassets/css.go` (`package buildassets`) con `func RenderCSS() *css.Stylesheet` usando `widgetstyle.For(&ui.ProfessionalForm{})` y `ui.PartField`, `ui.PartInput`, `ui.PartMessage`, `ui.PartSubmit`.
3. Borrar `ui/svg.go` y `ui/css.go`.
4. En `tests/ui_css_test.go`: quitar `//go:build !wasm`, importar `"github.com/veltylabs/staff_manager/ui/buildassets"` en lugar de `ui`, y verificar `buildassets.RenderCSS() == nil`.

## Verificación

```bash
gotest
```

Debe terminar en verde sin `sides ❌` (`vet ✅, style ✅, race ✅, tests ✅, wasm ✅, tests index ✅`).
