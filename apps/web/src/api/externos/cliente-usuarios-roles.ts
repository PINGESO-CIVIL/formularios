import createClient from "openapi-fetch"
import type { paths } from "./usuarios-roles"

/** Cliente tipado de PT6. La aplicación decide dónde está el proveedor o su mock. */
export function crearClienteUsuariosRoles(urlBase: string) {
  return createClient<paths>({ baseUrl: urlBase, credentials: "include" })
}
