package mixamen

import (
	"fmt"
	"slices"
	"strings"
)

type SaberBasico struct {
	codigo      string
	bloque      string
	descripcion string
	conceptos   []string
}

func nuevoSaberBasico(codigo, bloque, descripcion string) (SaberBasico, error) {
	codigo = strings.TrimSpace(codigo)
	bloque = strings.TrimSpace(bloque)
	descripcion = strings.TrimSpace(descripcion)

	if codigo == "" {
		return SaberBasico{}, fmt.Errorf("el código del saber básico no puede estar vacío")
	}
	if descripcion == "" {
		return SaberBasico{}, fmt.Errorf("la descripción del saber básico %q no puede estar vacía", codigo)
	}

	textoCompleto := bloque + " " + descripcion
	return SaberBasico{
		codigo:      codigo,
		bloque:      bloque,
		descripcion: descripcion,
		conceptos:   aislarConceptos(textoCompleto),
	}, nil
}

func (s SaberBasico) Codigo() string {
	return s.codigo
}

func (s SaberBasico) Bloque() string {
	return s.bloque
}

func (s SaberBasico) Descripcion() string {
	return s.descripcion
}

func (s SaberBasico) Conceptos() []string {
	return slices.Clone(s.conceptos)
}

func (s SaberBasico) Afinidad(conceptos []string) int {
	return contarCoincidencias(s.conceptos, conceptos)
}
