package mixamen

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Catalogo struct {
	criterios              map[string]string
	saberes                map[string]string
	ejerciciosPorEnunciado map[string]ejercicioMatematico
}

func (c *Catalogo) RegistrarCriterio(codigo, descripcion string) error {
	return registrarElemento(&c.criterios, "criterio de evaluación", codigo, descripcion)
}

func (c *Catalogo) RegistrarSaber(codigo, descripcion string) error {
	return registrarElemento(&c.saberes, "saber básico", codigo, descripcion)
}

func registrarElemento(destino *map[string]string, tipo, codigo, descripcion string) error {
	codigo = strings.TrimSpace(codigo)
	descripcion = strings.TrimSpace(descripcion)

	if codigo == "" {
		return fmt.Errorf("el código del %s no puede estar vacío", tipo)
	}
	if descripcion == "" {
		return fmt.Errorf("la descripción del %s %q no puede estar vacía", tipo, codigo)
	}
	if _, existe := (*destino)[codigo]; existe {
		return fmt.Errorf("el %s %q ya está registrado", tipo, codigo)
	}

	if *destino == nil {
		*destino = make(map[string]string)
	}
	(*destino)[codigo] = descripcion
	return nil
}

func (c *Catalogo) CatalogarEjercicio(enunciado string, codigosCriterios, codigosSaberes []string) error {
	enunciado = strings.TrimSpace(enunciado)
	if enunciado == "" {
		return errors.New("el enunciado del ejercicio no puede estar vacío")
	}
	if _, existe := c.ejerciciosPorEnunciado[enunciado]; existe {
		return errors.New("el ejercicio ya está catalogado")
	}

	criteriosLimpios, err := validarCodigos(c.criterios, "criterio de evaluación", codigosCriterios)
	if err != nil {
		return err
	}
	saberesLimpios, err := validarCodigos(c.saberes, "saber básico", codigosSaberes)
	if err != nil {
		return err
	}

	ejercicio, err := nuevoEjercicioMatematico(criteriosLimpios, saberesLimpios)
	if err != nil {
		return err
	}

	if c.ejerciciosPorEnunciado == nil {
		c.ejerciciosPorEnunciado = make(map[string]ejercicioMatematico)
	}
	c.ejerciciosPorEnunciado[enunciado] = ejercicio
	return nil
}

func (c *Catalogo) BuscarEjerciciosPorCriterio(codigo string) ([]string, error) {
	codigo = strings.TrimSpace(codigo)
	if codigo == "" {
		return nil, errors.New("el código del criterio de evaluación no puede estar vacío")
	}
	if _, existe := c.criterios[codigo]; !existe {
		return nil, fmt.Errorf("el criterio de evaluación %q no existe en el catálogo", codigo)
	}

	var resultado []string
	for enunciado, ej := range c.ejerciciosPorEnunciado {
		if ej.evaluaCriterio(codigo) {
			resultado = append(resultado, enunciado)
		}
	}
	slices.Sort(resultado)
	return resultado, nil
}

func validarCodigos(catalogo map[string]string, tipo string, codigos []string) ([]string, error) {
	limpios := make([]string, 0, len(codigos))
	for _, cod := range codigos {
		limpio := strings.TrimSpace(cod)
		if limpio == "" {
			return nil, fmt.Errorf("el código del %s no puede estar vacío", tipo)
		}
		if _, ok := catalogo[limpio]; !ok {
			return nil, fmt.Errorf("el %s %q no existe en el catálogo", tipo, limpio)
		}
		limpios = append(limpios, limpio)
	}
	return limpios, nil
}
