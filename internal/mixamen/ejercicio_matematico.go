package mixamen

import (
	"errors"
	"slices"
	"strings"
)

type EjercicioMatematico struct {
	enunciado string
	conceptos []string
	criterios []CriterioEvaluacion
	saberes   []SaberBasico
}

func newEjercicioMatematico(enunciado string, conceptos []string, criterios []CriterioEvaluacion, saberes []SaberBasico) (EjercicioMatematico, error) {
	enunciado = strings.TrimSpace(enunciado)
	if enunciado == "" {
		return EjercicioMatematico{}, errors.New("el enunciado del ejercicio no puede estar vacío")
	}
	if len(conceptos) == 0 {
		return EjercicioMatematico{}, errors.New("no se encontraron conceptos relacionados con el enunciado")
	}
	if len(saberes) == 0 {
		return EjercicioMatematico{}, errors.New("es necesario vincular el ejercicio al menos a un saber básico")
	}

	return EjercicioMatematico{
		enunciado: enunciado,
		conceptos: slices.Clone(conceptos),
		criterios: slices.Clone(criterios),
		saberes:   slices.Clone(saberes),
	}, nil
}
func (e EjercicioMatematico) Enunciado() string {
	return e.enunciado
}

func (e EjercicioMatematico) Conceptos() []string {
	return slices.Clone(e.conceptos)
}

func (e EjercicioMatematico) Criterios() []CriterioEvaluacion {
	return slices.Clone(e.criterios)
}

func (e EjercicioMatematico) Saberes() []SaberBasico {
	return slices.Clone(e.saberes)
}

func (e EjercicioMatematico) CriterioPendiente() bool {
	return len(e.criterios) == 0
}

func (e EjercicioMatematico) Aviso() string {
	if !e.CriterioPendiente() {
		return ""
	}
	return "no se ha podido encontrar un criterio de evaluación automáticamente; pendiente de revisión por la profesora"
}
