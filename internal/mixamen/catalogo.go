package mixamen

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const maxVinculosPorTipo = 3

type Catalogo struct {
	criterios              map[string]CriterioEvaluacion
	saberes                map[string]SaberBasico
	vocabulario            map[string]struct{}
	ejerciciosPorEnunciado map[string]EjercicioMatematico
}

func NewCatalogo(listaCriterios []CriterioEvaluacion, listaSaberes []SaberBasico) (*Catalogo, error) {
	cat := &Catalogo{
		criterios:              make(map[string]CriterioEvaluacion, len(listaCriterios)),
		saberes:                make(map[string]SaberBasico, len(listaSaberes)),
		vocabulario:            make(map[string]struct{}),
		ejerciciosPorEnunciado: make(map[string]EjercicioMatematico),
	}

	for _, c := range listaCriterios {
		if c.Codigo() == "" {
			return nil, errors.New("el criterio no puede tener código vacío")
		}
		if _, dup := cat.criterios[c.Codigo()]; dup {
			return nil, fmt.Errorf("criterio duplicado %q en el catálogo", c.Codigo())
		}
		cat.criterios[c.Codigo()] = c
		for _, concepto := range aislarConceptos(c.Descripcion()) {
			cat.vocabulario[concepto] = struct{}{}
		}
	}

	for _, s := range listaSaberes {
		if s.Codigo() == "" {
			return nil, errors.New("el saber básico no puede tener código vacío")
		}
		if _, dup := cat.saberes[s.Codigo()]; dup {
			return nil, fmt.Errorf("saber básico duplicado %q en el catálogo", s.Codigo())
		}
		cat.saberes[s.Codigo()] = s
		for _, concepto := range aislarConceptos(s.Descripcion()) {
			cat.vocabulario[concepto] = struct{}{}
		}
	}

	return cat, nil
}

func (c *Catalogo) Criterio(codigo string) (CriterioEvaluacion, error) {
	codigo = strings.TrimSpace(codigo)
	crit, ok := c.criterios[codigo]
	if !ok {
		return CriterioEvaluacion{}, fmt.Errorf("el criterio %q no existe en el catálogo", codigo)
	}
	return crit, nil
}

func (c *Catalogo) Saber(codigo string) (SaberBasico, error) {
	codigo = strings.TrimSpace(codigo)
	saber, ok := c.saberes[codigo]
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

	clave := claveEnunciado(enunciado)
	if _, existe := c.ejerciciosPorEnunciado[clave]; existe {
		return EjercicioMatematico{}, errors.New("el ejercicio ya está catalogado")
	}

	conceptos := c.filtrarEnVocabulario(aislarConceptos(enunciado))
	if len(conceptos) == 0 {
		return EjercicioMatematico{}, errors.New("no se pudieron aislar conceptos matemáticos en el enunciado")
	}

	criterios := seleccionarMasAfines(c.criterios, conceptos)
	saberes := seleccionarMasAfines(c.saberes, conceptos)

	if len(criterios) == 0 && len(saberes) > 0 {
		criterios = seleccionarMasAfines(c.criterios, conceptosDe(saberes))
	} else if len(saberes) == 0 && len(criterios) > 0 {
		saberes = seleccionarMasAfines(c.saberes, conceptosDe(criterios))
	}

	ej, err := newEjercicioMatematico(enunciado, conceptos, criterios, saberes)
	if err != nil {
		return EjercicioMatematico{}, err
	}

	c.ejerciciosPorEnunciado[clave] = ej
	return ej, nil
}

type vinculable interface {
	Codigo() string
	Descripcion() string
	afinidad(conceptos []string) int
}

func (c *Catalogo) filtrarEnVocabulario(conceptos []string) []string {
	var filtrados []string
	for _, concepto := range conceptos {
		if _, ok := c.vocabulario[concepto]; ok {
			filtrados = append(filtrados, concepto)
		}
	}
	return filtrados
}

func conceptosDe[T vinculable](elementos []T) []string {
	var b strings.Builder
	for _, elem := range elementos {
		b.WriteString(elem.Descripcion())
		b.WriteByte(' ')
	}
	return aislarConceptos(b.String())
}

func seleccionarMasAfines[T vinculable](elementos map[string]T, conceptos []string) []T {
	type candidato struct {
		elem  T
		score int
	}

	var candidatos []candidato
	for _, elem := range elementos {
		if score := elem.afinidad(conceptos); score > 0 {
			candidatos = append(candidatos, candidato{elem: elem, score: score})
		}
	}

	slices.SortFunc(candidatos, func(a, b candidato) int {
		if res := cmp.Compare(b.score, a.score); res != 0 {
			return res
		}
		return compararCodigos(a.elem.Codigo(), b.elem.Codigo())
	})

	limite := min(len(candidatos), maxVinculosPorTipo)
	res := make([]T, limite)
	for i := range limite {
		res[i] = candidatos[i].elem
	}
	return res
}

func compararCodigos(a, b string) int {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	for i := range min(len(pa), len(pb)) {
		na, errA := strconv.Atoi(pa[i])
		nb, errB := strconv.Atoi(pb[i])
		if errA == nil && errB == nil {
			if res := cmp.Compare(na, nb); res != 0 {
				return res
			}
			continue
		}
		if res := cmp.Compare(pa[i], pb[i]); res != 0 {
			return res
		}
	}
	return cmp.Compare(len(pa), len(pb))
}

func claveEnunciado(enunciado string) string {
	return strings.ToLower(strings.Join(strings.Fields(enunciado), " "))
}
