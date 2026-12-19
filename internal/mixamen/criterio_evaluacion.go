package mixamen

import (
	"errors"
	"fmt"
	"strings"
)

type CriterioEvaluacion struct {
	codigo      string
	descripcion string
	conceptos   []string
}

func NewCriterioEvaluacion(codigo, descripcion string) (CriterioEvaluacion, error) {
	codigo = strings.TrimSpace(codigo)
	descripcion = strings.TrimSpace(descripcion)

	if codigo == "" {
		return CriterioEvaluacion{}, errors.New("el código del criterio de evaluación no puede estar vacío")
	}
	if descripcion == "" {
		return CriterioEvaluacion{}, fmt.Errorf("la descripción del criterio %q no puede estar vacía", codigo)
	}

	return CriterioEvaluacion{
		codigo:      codigo,
		descripcion: descripcion,
		conceptos:   aislarConceptos(descripcion),
	}, nil
}

func (c CriterioEvaluacion) Codigo() string {
	return c.codigo
}

func (c CriterioEvaluacion) Descripcion() string {
	return c.descripcion
}

func (c CriterioEvaluacion) afinidad(conceptos []string) int {
	return contarCoincidencias(c.conceptos, conceptos)
}
