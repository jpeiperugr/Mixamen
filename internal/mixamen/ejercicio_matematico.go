package mixamen

import (
	"errors"
	"fmt"
	"strings"
)

type ejercicioMatematico struct {
	criterios map[string]struct{}
	saberes   map[string]struct{}
}

func nuevoEjercicioMatematico(codigosCriterios, codigosSaberes []string) (ejercicioMatematico, error) {
	if len(codigosCriterios) == 0 || len(codigosSaberes) == 0 {
		return ejercicioMatematico{}, errors.New("el ejercicio debe tener al menos un criterio y un saber básico")
	}

	criterios, err := aConjunto(codigosCriterios, "criterio de evaluación")
	if err != nil {
		return ejercicioMatematico{}, err
	}

	saberes, err := aConjunto(codigosSaberes, "saber básico")
	if err != nil {
		return ejercicioMatematico{}, err
	}

	return ejercicioMatematico{
		criterios: criterios,
		saberes:   saberes,
	}, nil
}

func aConjunto(codigos []string, tipo string) (map[string]struct{}, error) {
	conjunto := make(map[string]struct{}, len(codigos))
	for _, cod := range codigos {
		limpio := strings.TrimSpace(cod)
		if limpio == "" {
			return nil, fmt.Errorf("el código del %s no puede estar vacío", tipo)
		}
		conjunto[limpio] = struct{}{}
	}
	return conjunto, nil
}

func (e ejercicioMatematico) evaluaCriterio(codigoCriterio string) bool {
	_, ok := e.criterios[codigoCriterio]
	return ok
}
