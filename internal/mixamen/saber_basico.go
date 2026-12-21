package mixamen

import (
	"errors"
	"fmt"
	"strings"
)

type SaberBasico struct {
	codigo      string
	descripcion string
	conceptos   []string
}

func NewSaberBasico(codigo, descripcion string) (SaberBasico, error) {
	codigo = strings.TrimSpace(codigo)
	descripcion = strings.TrimSpace(descripcion)

	if codigo == "" {
		return SaberBasico{}, errors.New("el código del saber básico no puede estar vacío")
	}
	if descripcion == "" {
		return SaberBasico{}, fmt.Errorf("la descripción del saber básico %q no puede estar vacía", codigo)
	}

	return SaberBasico{
		codigo:      codigo,
		descripcion: descripcion,
		conceptos:   aislarConceptos(descripcion),
	}, nil
}

func (s SaberBasico) Codigo() string {
	return s.codigo
}

func (s SaberBasico) Descripcion() string {
	return s.descripcion
}

func (s SaberBasico) afinidad(conceptos []string) int {
	return contarCoincidencias(s.conceptos, conceptos)
}
