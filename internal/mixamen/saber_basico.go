package mixamen

import (
	"errors"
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

func NewSaberBasico(codigo, bloque, descripcion string) (SaberBasico, error) {
	codigo = strings.TrimSpace(codigo)
	bloque = strings.TrimSpace(bloque)
	descripcion = strings.TrimSpace(descripcion)

	if codigo == "" {
		return SaberBasico{}, errors.New("el código del saber básico no puede estar vacío")
	}
	if bloque == "" {
		return SaberBasico{}, fmt.Errorf("el bloque del saber básico %q no puede estar vacío", codigo)
	}
	if descripcion == "" {
		return SaberBasico{}, fmt.Errorf("la descripción del saber básico %q no puede estar vacía", codigo)
	}

	return SaberBasico{
		codigo:      codigo,
		bloque:      bloque,
		descripcion: descripcion,
		conceptos:   aislarConceptos(descripcion),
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

func (s SaberBasico) afinidad(conceptos []string) int {
	return contarCoincidencias(s.conceptos, conceptos)
}
