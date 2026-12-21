package mixamen

import (
	"fmt"
	"slices"
	"strings"
)

type CriterioEvaluacion struct {
	codigo      string
	descripcion string
	conceptos   []string
}

func nuevoCriterioEvaluacion(codigo, descripcion string) (CriterioEvaluacion, error) {
	codigo = strings.TrimSpace(codigo)
	descripcion = strings.TrimSpace(descripcion)

	if codigo == "" {
		return CriterioEvaluacion{}, fmt.Errorf("el código del criterio de evaluación no puede estar vacío")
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

func (c CriterioEvaluacion) Conceptos() []string {
	return slices.Clone(c.conceptos)
}

func (c CriterioEvaluacion) Afinidad(conceptos []string) int {
	return contarCoincidencias(c.conceptos, conceptos)
}
