package mixamen

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const maxVinculosPorTipo = 3

type Catalogo struct {
	criterios  map[string]CriterioEvaluacion
	saberes    map[string]SaberBasico
	ejercicios map[string]EjercicioMatematico
}

func NewCatalogo(rutaHTML string) (Catalogo, error) {
	listaCriterios, listaSaberes, err := leerCurriculoHTML(rutaHTML)
	if err != nil {
		return Catalogo{}, err
	}

	cat := Catalogo{
		criterios:  make(map[string]CriterioEvaluacion, len(listaCriterios)),
		saberes:    make(map[string]SaberBasico, len(listaSaberes)),
		ejercicios: make(map[string]EjercicioMatematico),
	}

	for _, c := range listaCriterios {
		if _, dup := cat.criterios[c.Codigo()]; dup {
			return Catalogo{}, fmt.Errorf("criterio duplicado %q en el currículo", c.Codigo())
		}
		cat.criterios[c.Codigo()] = c
	}

	for _, s := range listaSaberes {
		if _, dup := cat.saberes[s.Codigo()]; dup {
			return Catalogo{}, fmt.Errorf("saber básico duplicado %q en el currículo", s.Codigo())
		}
		cat.saberes[s.Codigo()] = s
	}

	return cat, nil
}

func (c *Catalogo) Criterio(codigo string) (CriterioEvaluacion, error) {
	crit, ok := c.criterios[strings.TrimSpace(codigo)]
	if !ok {
		return CriterioEvaluacion{}, fmt.Errorf("el criterio %q no existe en el catálogo", codigo)
	}
	return crit, nil
}

func (c *Catalogo) Saber(codigo string) (SaberBasico, error) {
	saber, ok := c.saberes[strings.TrimSpace(codigo)]
	if !ok {
		return SaberBasico{}, fmt.Errorf("el saber básico %q no existe en el catálogo", codigo)
	}
	return saber, nil
}

func (c *Catalogo) CatalogarEjercicio(enunciado string) (EjercicioMatematico, error) {
	enunciado = strings.TrimSpace(enunciado)
	if enunciado == "" {
		return EjercicioMatematico{}, errors.New("el enunciado del ejercicio no puede estar vacío")
	}
	if _, existe := c.ejercicios[enunciado]; existe {
		return EjercicioMatematico{}, errors.New("el ejercicio ya está catalogado")
	}

	conceptos := aislarConceptos(enunciado)
	if len(conceptos) == 0 {
		return EjercicioMatematico{}, errors.New("no se pudieron aislar conceptos matemáticos en el enunciado")
	}

	criterios := c.seleccionarCriterios(conceptos)
	saberes := c.seleccionarSaberes(conceptos)

	ej, err := nuevoEjercicioMatematico(enunciado, conceptos, criterios, saberes)
	if err != nil {
		return EjercicioMatematico{}, err
	}

	if c.ejercicios == nil {
		c.ejercicios = make(map[string]EjercicioMatematico)
	}
	c.ejercicios[enunciado] = ej
	return ej, nil
}

func (c *Catalogo) seleccionarCriterios(conceptos []string) []CriterioEvaluacion {
	type candidato struct {
		crit  CriterioEvaluacion
		score int
	}

	var candidatos []candidato
	for _, crit := range c.criterios {
		if score := crit.Afinidad(conceptos); score > 0 {
			candidatos = append(candidatos, candidato{crit: crit, score: score})
		}
	}

	slices.SortFunc(candidatos, func(a, b candidato) int {
		if res := cmp.Compare(b.score, a.score); res != 0 {
			return res
		}
		return cmp.Compare(a.crit.Codigo(), b.crit.Codigo())
	})

	limite := min(len(candidatos), maxVinculosPorTipo)
	res := make([]CriterioEvaluacion, limite)
	for i := range limite {
		res[i] = candidatos[i].crit
	}
	return res
}

func (c *Catalogo) seleccionarSaberes(conceptos []string) []SaberBasico {
	type candidato struct {
		saber SaberBasico
		score int
	}

	var candidatos []candidato
	for _, saber := range c.saberes {
		if score := saber.Afinidad(conceptos); score > 0 {
			candidatos = append(candidatos, candidato{saber: saber, score: score})
		}
	}

	slices.SortFunc(candidatos, func(a, b candidato) int {
		if res := cmp.Compare(b.score, a.score); res != 0 {
			return res
		}
		return cmp.Compare(a.saber.Codigo(), b.saber.Codigo())
	})

	limite := min(len(candidatos), maxVinculosPorTipo)
	res := make([]SaberBasico, limite)
	for i := range limite {
		res[i] = candidatos[i].saber
	}
	return res
}
