import { createRoot } from "react-dom/client"
import { AppDesarrollo } from "./app/app-desarrollo"
import "./styles.css"

async function iniciar() {
  if (import.meta.env.VITE_MOCKS === "true") {
    const { worker } = await import("./mocks/browser")
    await worker.start({ onUnhandledRequest: "bypass" })
  }
  createRoot(document.getElementById("root")!).render(<AppDesarrollo />)
}

void iniciar()
