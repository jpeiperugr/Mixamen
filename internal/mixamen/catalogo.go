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
	diccionario            DiccionarioConceptos
	ejerciciosPorEnunciado map[string]EjercicioMatematico
}

func NewCatalogo(listaCriterios []CriterioEvaluacion, listaSaberes []SaberBasico, diccionario DiccionarioConceptos) (*Catalogo, error) {
	cat := &Catalogo{
		criterios:              make(map[string]CriterioEvaluacion, len(listaCriterios)),
		saberes:                make(map[string]SaberBasico, len(listaSaberes)),
		diccionario:            diccionario,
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
	}

	for _, s := range listaSaberes {
		if s.Codigo() == "" {
			return nil, errors.New("el saber básico no puede tener código vacío")
		}
		if _, dup := cat.saberes[s.Codigo()]; dup {
			return nil, fmt.Errorf("saber básico duplicado %q en el catálogo", s.Codigo())
		}
		cat.saberes[s.Codigo()] = s
	}

	if err := diccionario.validarSaberes(cat.saberes); err != nil {
		return nil, err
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

	conceptos, _ := c.identificarConceptos(enunciado)
	if len(conceptos) == 0 {
		return EjercicioMatematico{}, errors.New("no se pudieron aislar conceptos matemáticos en el enunciado")
	}

	var claves []string
	for _, con := range conceptos {
		claves = append(claves, aislarTerminos(con)...)
	}
	slices.Sort(claves)
	claves = slices.Compact(claves)

	criterios := seleccionarMasAfines(c.criterios, claves)
	saberes := seleccionarMasAfines(c.saberes, claves)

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

func conceptosDe[T vinculable](elementos []T) []string {
	var b strings.Builder
	for _, elem := range elementos {
		b.WriteString(elem.Descripcion())
		b.WriteByte(' ')
	}
	return aislarTerminos(b.String())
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

func (c *Catalogo) identificarConceptos(enunciado string) ([]string, []string) {
	tokens := normalizarTokens(enunciado)
	if len(tokens) == 0 {
		return nil, nil
	}

	ocupado := make([]bool, len(tokens))
	c.diccionario.marcarIgnorados(tokens, ocupado)
	activos := c.diccionario.contextosActivos(tokens, ocupado)
	saberesVistos := make(map[string]struct{})
	var conceptos, saberes []string

	for _, entrada := range c.diccionario.entradas {
		n := len(entrada.tokens)
		encontrado := false
		for i := 0; i <= len(tokens)-n; i++ {
			if slices.Contains(ocupado[i:i+n], true) || !slices.Equal(tokens[i:i+n], entrada.tokens) {
				continue
			}
			for j := i; j < i+n; j++ {
				ocupado[j] = true
			}
			encontrado = true
		}
		if !encontrado {
			continue
		}

		codigos := slices.Clone(entrada.saberes)
		for ctx, lista := range entrada.contextos {
			if activos[ctx] {
				codigos = append(codigos, lista...)
			}
		}
		if len(codigos) == 0 {
			continue
		}

		conceptos = append(conceptos, entrada.nombre)
		for _, cod := range codigos {
			if _, ya := saberesVistos[cod]; !ya {
				saberesVistos[cod] = struct{}{}
				saberes = append(saberes, cod)
			}
		}
	}

	slices.Sort(conceptos)
	slices.SortFunc(saberes, compararCodigos)
	return conceptos, saberes
}
