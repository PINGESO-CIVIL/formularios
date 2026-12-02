package service

import (
	"fmt"
	"sort"
	"strings"
)

// Validación estructural y de límites para esquema_ui (issue #10, RN-FOR-08, MF-28,
// contracts/form-schema.md). No conoce HTTP: devuelve *ErrorValidacion con punteros
// RFC 6901 desde /esquema_ui, en español y sin repetir valores enviados.

const (
	maxProfundidadEsquemaUI = 8    // niveles máximos de anidación en esquema_ui
	maxNodosEsquemaUI       = 2000 // objetos, listas y valores máximos en esquema_ui
)

// ValidarEsquemaUI verifica que esquemaUI respete los límites de profundidad y tamaño y
// la estructura documentada en contracts/form-schema.md (orden, secciones y campos).
// Un mapa nil o vacío es válido porque todas las claves son opcionales.
func ValidarEsquemaUI(esquemaUI map[string]any) error {
	if len(esquemaUI) == 0 {
		return nil
	}

	invalido := func(puntero, mensaje string) error {
		return &ErrorValidacion{
			Detalle: "El esquema de presentación (esquema_ui) no es válido.",
			Errores: []ErrorCampo{{Puntero: puntero, Mensaje: mensaje}},
		}
	}

	profundidad, nodos := medirDocumento(esquemaUI, 1)
	if profundidad > maxProfundidadEsquemaUI {
		return invalido("/esquema_ui",
			fmt.Sprintf("El esquema UI no puede tener más de %d niveles de anidación.", maxProfundidadEsquemaUI))
	}
	if nodos > maxNodosEsquemaUI {
		return invalido("/esquema_ui",
			fmt.Sprintf("El esquema UI es demasiado grande: como máximo %d elementos.", maxNodosEsquemaUI))
	}

	if _, err := aDocumentoJSON(esquemaUI); err != nil {
		return invalido("/esquema_ui", "El esquema UI no es un documento JSON válido.")
	}

	var errores []ErrorCampo
	agregar := func(puntero, mensaje string) {
		errores = append(errores, ErrorCampo{Puntero: puntero, Mensaje: mensaje})
	}

	if orden, ok := esquemaUI["orden"]; ok {
		validarListaNombresCampo(orden, "/esquema_ui/orden", agregar)
	}
	if secciones, ok := esquemaUI["secciones"]; ok {
		validarSeccionesUI(secciones, agregar)
	}
	if campos, ok := esquemaUI["campos"]; ok {
		validarCamposUI(campos, agregar)
	}

	if len(errores) == 0 {
		return nil
	}
	sort.SliceStable(errores, func(i, j int) bool { return errores[i].Puntero < errores[j].Puntero })
	return &ErrorValidacion{
		Detalle: "El esquema de presentación (esquema_ui) no es válido.",
		Errores: errores,
	}
}

func validarListaNombresCampo(v any, puntero string, agregar func(string, string)) {
	switch lista := v.(type) {
	case []string:
		for i, item := range lista {
			if strings.TrimSpace(item) == "" {
				agregar(fmt.Sprintf("%s/%d", puntero, i), "Debe ser un nombre de campo no vacío.")
			}
		}
	case []any:
		for i, item := range lista {
			s, ok := item.(string)
			if !ok || strings.TrimSpace(s) == "" {
				agregar(fmt.Sprintf("%s/%d", puntero, i), "Debe ser un nombre de campo no vacío.")
			}
		}
	default:
		agregar(puntero, "Debe ser una lista de nombres de campo.")
	}
}

func validarSeccionesUI(v any, agregar func(string, string)) {
	lista, ok := v.([]any)
	if !ok {
		agregar("/esquema_ui/secciones", "Debe ser una lista de secciones.")
		return
	}
	for i, item := range lista {
		base := fmt.Sprintf("/esquema_ui/secciones/%d", i)
		sec, ok := item.(map[string]any)
		if !ok {
			agregar(base, "Cada sección debe ser un objeto.")
			continue
		}
		titulo, tieneTitulo := sec["titulo"]
		if !tieneTitulo {
			agregar(base+"/titulo", "Este campo es obligatorio.")
		} else if s, ok := titulo.(string); !ok || strings.TrimSpace(s) == "" {
			agregar(base+"/titulo", "Debe ser un texto no vacío.")
		}
		if desc, tieneDesc := sec["descripcion"]; tieneDesc {
			if _, ok := desc.(string); !ok {
				agregar(base+"/descripcion", "Debe ser texto.")
			}
		}
		campos, tieneCampos := sec["campos"]
		if !tieneCampos {
			agregar(base+"/campos", "Este campo es obligatorio.")
		} else {
			validarListaNombresCampo(campos, base+"/campos", agregar)
		}
	}
}

func validarCamposUI(v any, agregar func(string, string)) {
	mapa, ok := v.(map[string]any)
	if !ok {
		agregar("/esquema_ui/campos", "Debe ser un objeto indexado por nombre de campo.")
		return
	}
	for nombre, raw := range mapa {
		base := "/esquema_ui/campos/" + escaparPuntero(nombre)
		cfg, ok := raw.(map[string]any)
		if !ok {
			agregar(base, "La configuración del campo debe ser un objeto.")
			continue
		}
		if w, ok := cfg["widget"]; ok {
			if s, ok := w.(string); !ok || strings.TrimSpace(s) == "" {
				agregar(base+"/widget", "Debe ser un texto no vacío.")
			}
		}
		for _, clave := range []string{"etiqueta", "ayuda", "marcador"} {
			if val, ok := cfg[clave]; ok {
				if _, ok := val.(string); !ok {
					agregar(base+"/"+clave, "Debe ser texto.")
				}
			}
		}
		if vis, ok := cfg["visible_si"]; ok {
			validarVisibleSiUI(vis, base+"/visible_si", agregar)
		}
	}
}

func validarVisibleSiUI(v any, puntero string, agregar func(string, string)) {
	regla, ok := v.(map[string]any)
	if !ok {
		agregar(puntero, "Debe ser un objeto con las claves campo e igual.")
		return
	}
	campo, tieneCampo := regla["campo"]
	if !tieneCampo {
		agregar(puntero+"/campo", "Este campo es obligatorio.")
	} else if s, ok := campo.(string); !ok || strings.TrimSpace(s) == "" {
		agregar(puntero+"/campo", "Debe ser un nombre de campo no vacío.")
	}
	if _, tieneIgual := regla["igual"]; !tieneIgual {
		agregar(puntero+"/igual", "Este campo es obligatorio.")
	}
}
