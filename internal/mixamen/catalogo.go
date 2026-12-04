package mixamen

import (
	"errors"
	"slices"
	"strings"
)

var (
	ErrCodigoVacio                = errors.New("el código no puede estar vacío")
	ErrDescripcionVacia           = errors.New("la descripción no puede estar vacía")
	ErrCriterioDuplicado          = errors.New("el criterio de evaluación ya está registrado")
	ErrCriterioNoEncontrado       = errors.New("el criterio de evaluación no existe en el catálogo")
	ErrSaberDuplicado             = errors.New("el saber básico ya está registrado")
	ErrSaberNoEncontrado          = errors.New("el saber básico no existe en el catálogo")
	ErrEnunciadoVacio             = errors.New("el enunciado del ejercicio no puede estar vacío")
	ErrEjercicioDuplicado         = errors.New("el ejercicio ya está catalogado")
	ErrSinJustificacionCurricular = errors.New("el ejercicio debe tener al menos un criterio y un saber básico")
)

type Catalogo struct {
	criterios              map[string]criterioEvaluacion
	saberes                map[string]saberBasico
	ejerciciosPorEnunciado map[string]ejercicioMatematico
}

func NuevoCatalogo() *Catalogo {
	return &Catalogo{
		criterios:              make(map[string]criterioEvaluacion),
		saberes:                make(map[string]saberBasico),
		ejerciciosPorEnunciado: make(map[string]ejercicioMatematico),
	}
}

func (c *Catalogo) RegistrarCriterio(codigo, descripcion string) error {
	codigo = strings.TrimSpace(codigo)
	descripcion = strings.TrimSpace(descripcion)

	nuevo, err := nuevoCriterioEvaluacion(codigo, descripcion)
	if err != nil {
		return err
	}
	if _, existe := c.criterios[codigo]; existe {
		return ErrCriterioDuplicado
	}

	c.criterios[codigo] = nuevo
	return nil
}

func (c *Catalogo) RegistrarSaber(codigo, descripcion string) error {
	codigo = strings.TrimSpace(codigo)
	descripcion = strings.TrimSpace(descripcion)

	nuevo, err := nuevoSaberBasico(codigo, descripcion)
	if err != nil {
		return err
	}
	if _, existe := c.saberes[codigo]; existe {
		return ErrSaberDuplicado
	}

	c.saberes[codigo] = nuevo
	return nil
}

func (c *Catalogo) CatalogarEjercicio(enunciado string, codigosCriterios, codigosSaberes []string) error {
	enunciado = strings.TrimSpace(enunciado)
	if enunciado == "" {
		return ErrEnunciadoVacio
	}
	if _, existe := c.ejerciciosPorEnunciado[enunciado]; existe {
		return ErrEjercicioDuplicado
	}

	criterios, err := c.resolverCriterios(codigosCriterios)
	if err != nil {
		return err
	}
	saberes, err := c.resolverSaberes(codigosSaberes)
	if err != nil {
		return err
	}

	ejercicio, err := nuevoEjercicioMatematico(criterios, saberes)
	if err != nil {
		return err
	}

	c.ejerciciosPorEnunciado[enunciado] = ejercicio
	return nil
}

func (c *Catalogo) BuscarEjerciciosPorCriterio(codigo string) ([]string, error) {
	codigo = strings.TrimSpace(codigo)
	if codigo == "" {
		return nil, ErrCodigoVacio
	}

	criterio, existe := c.criterios[codigo]
	if !existe {
		return nil, ErrCriterioNoEncontrado
	}

	var resultado []string
	for enunciado, ej := range c.ejerciciosPorEnunciado {
		if _, ok := ej.criterios[criterio]; ok {
			resultado = append(resultado, enunciado)
		}
	}
	slices.Sort(resultado)
	return resultado, nil
}

func (c *Catalogo) resolverCriterios(codigos []string) ([]criterioEvaluacion, error) {
	res := make([]criterioEvaluacion, 0, len(codigos))
	for _, cod := range codigos {
		crit, ok := c.criterios[strings.TrimSpace(cod)]
		if !ok {
			return nil, ErrCriterioNoEncontrado
		}
		res = append(res, crit)
	}
	return res, nil
}

func (c *Catalogo) resolverSaberes(codigos []string) ([]saberBasico, error) {
	res := make([]saberBasico, 0, len(codigos))
	for _, cod := range codigos {
		sab, ok := c.saberes[strings.TrimSpace(cod)]
		if !ok {
			return nil, ErrSaberNoEncontrado
		}
		res = append(res, sab)
	}
	return res, nil
}
