package api

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// plazoOperacion es lo máximo que una operación puede ocupar la base de datos, contando
// la espera por una conexión libre y todas sus consultas (MF-06).
const plazoOperacion = 5 * time.Second

// mensajePlazoVencido es lo que ve el cliente cuando vence plazoOperacion.
const mensajePlazoVencido = "El servicio tardó demasiado en responder. Vuelva a intentarlo en unos momentos."

// middlewarePlazo corta las operaciones que superan plazo. Va después de la autorización,
// que ya tiene su propio límite para la descarga de llaves. Al vencer, pgx cancela la
// consulta en curso y la transacción se revierte.
func middlewarePlazo(plazo time.Duration) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		conPlazo, cancelar := context.WithTimeout(ctx.Context(), plazo)
		defer cancelar()
		next(huma.WithContext(ctx, conPlazo))
	}
}
