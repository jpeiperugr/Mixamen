package mixamen

import (
	"slices"
	"strings"
	"testing"
)

func catalogoBase(t *testing.T) Catalogo {
	t.Helper()

	var cat Catalogo
	if err := cat.RegistrarCriterio("1.1", "Interpretar problemas matemáticos"); err != nil {
		t.Fatalf("error inesperado al registrar criterio 1.1: %v", err)
	}
	if err := cat.RegistrarCriterio("2.1", "Comprobar soluciones"); err != nil {
		t.Fatalf("error inesperado al registrar criterio 2.1: %v", err)
	}
	if err := cat.RegistrarSaber("2.A.2.3.", "Números enteros, fraccionarios, decimales y raíces"); err != nil {
		t.Fatalf("error inesperado al registrar saber 2.A.2.3.: %v", err)
	}
	return cat
}

func comprobarError(t *testing.T, err error, errEsperado string) {
	t.Helper()

	if errEsperado == "" {
		if err != nil {
			t.Fatalf("no se esperaba error, pero se obtuvo: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("se esperaba error que contuviera %q, pero err fue nil", errEsperado)
	}
	if !strings.Contains(err.Error(), errEsperado) {
		t.Fatalf("error = %q, se esperaba que contuviera %q", err.Error(), errEsperado)
	}
}

func TestRegistrarCriterio(t *testing.T) {
	t.Parallel()

	casos := []struct {
		nombre      string
		precargar   bool
		codigo      string
		descripcion string
		errEsperado string
	}{
		{nombre: "registra criterio valido", codigo: "1.1", descripcion: "Interpretar problemas", errEsperado: ""},
		{nombre: "falla con codigo vacio", codigo: "   ", descripcion: "Interpretar problemas", errEsperado: "código"},
		{nombre: "falla con descripcion vacia", codigo: "1.1", descripcion: "   ", errEsperado: "descripción"},
		{nombre: "falla con criterio duplicado", precargar: true, codigo: "1.1", descripcion: "Otra descripción", errEsperado: "ya está registrado"},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			t.Parallel()
			var cat Catalogo
			if tc.precargar {
				if err := cat.RegistrarCriterio("1.1", "Interpretar problemas"); err != nil {
					t.Fatalf("error inesperado al precargar: %v", err)
				}
			}

			err := cat.RegistrarCriterio(tc.codigo, tc.descripcion)
			comprobarError(t, err, tc.errEsperado)
		})
	}
}

func TestRegistrarSaber(t *testing.T) {
	t.Parallel()

	casos := []struct {
		nombre      string
		precargar   bool
		codigo      string
		descripcion string
		errEsperado string
	}{
		{nombre: "registra saber valido", codigo: "2.A.2.3.", descripcion: "Números racionales", errEsperado: ""},
		{nombre: "falla con codigo vacio", codigo: "   ", descripcion: "Números racionales", errEsperado: "código"},
		{nombre: "falla con descripcion vacia", codigo: "2.A.2.3.", descripcion: "   ", errEsperado: "descripción"},
		{nombre: "falla con saber duplicado", precargar: true, codigo: "2.A.2.3.", descripcion: "Otra descripción", errEsperado: "ya está registrado"},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			t.Parallel()
			var cat Catalogo
			if tc.precargar {
				if err := cat.RegistrarSaber("2.A.2.3.", "Números racionales"); err != nil {
					t.Fatalf("error inesperado al precargar: %v", err)
				}
			}

			err := cat.RegistrarSaber(tc.codigo, tc.descripcion)
			comprobarError(t, err, tc.errEsperado)
		})
	}
}

func TestCatalogarEjercicio(t *testing.T) {
	t.Parallel()

	casos := []struct {
		nombre      string
		precargar   bool
		enunciado   string
		criterios   []string
		saberes     []string
		errEsperado string
	}{
		{
			nombre:      "cataloga ejercicio correctamente",
			enunciado:   "Calcula 3/4 de 120 euros.",
			criterios:   []string{"1.1"},
			saberes:     []string{"2.A.2.3."},
			errEsperado: "",
		},
		{
			nombre:      "falla con enunciado vacio",
			enunciado:   "   ",
			criterios:   []string{"1.1"},
			saberes:     []string{"2.A.2.3."},
			errEsperado: "enunciado",
		},
		{
			nombre:      "falla con ejercicio duplicado",
			precargar:   true,
			enunciado:   "Calcula 3/4 de 120 euros.",
			criterios:   []string{"1.1"},
			saberes:     []string{"2.A.2.3."},
			errEsperado: "ya está catalogado",
		},
		{
			nombre:      "falla si falta criterio",
			enunciado:   "Ejercicio sin criterios",
			criterios:   nil,
			saberes:     []string{"2.A.2.3."},
			errEsperado: "al menos un criterio y un saber básico",
		},
		{
			nombre:      "falla si falta saber basico",
			enunciado:   "Ejercicio sin saberes",
			criterios:   []string{"1.1"},
			saberes:     nil,
			errEsperado: "al menos un criterio y un saber básico",
		},
		{
			nombre:      "falla si hay un codigo de criterio vacio",
			enunciado:   "Ejercicio con codigo vacio",
			criterios:   []string{"   "},
			saberes:     []string{"2.A.2.3."},
			errEsperado: "código",
		},
		{
			nombre:      "falla si el criterio no existe en el catalogo",
			enunciado:   "Otro ejercicio",
			criterios:   []string{"9.9"},
			saberes:     []string{"2.A.2.3."},
			errEsperado: "criterio de evaluación \"9.9\" no existe",
		},
		{
			nombre:      "falla si el saber no existe en el catalogo",
			enunciado:   "Otro ejercicio",
			criterios:   []string{"1.1"},
			saberes:     []string{"9.Z.9."},
			errEsperado: "saber básico \"9.Z.9.\" no existe",
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			t.Parallel()
			cat := catalogoBase(t)

			if tc.precargar {
				if err := cat.CatalogarEjercicio("Calcula 3/4 de 120 euros.", []string{"1.1"}, []string{"2.A.2.3."}); err != nil {
					t.Fatalf("error inesperado al precargar ejercicio: %v", err)
				}
			}

			err := cat.CatalogarEjercicio(tc.enunciado, tc.criterios, tc.saberes)
			comprobarError(t, err, tc.errEsperado)

			if tc.errEsperado == "" {
				guardados, errBuscar := cat.BuscarEjerciciosPorCriterio("1.1")
				if errBuscar != nil {
					t.Fatalf("error al verificar ejercicio guardado: %v", errBuscar)
				}
				if !slices.Equal(guardados, []string{tc.enunciado}) {
					t.Fatalf("ejercicios guardados = %v, esperado [%q]", guardados, tc.enunciado)
				}
			}
		})
	}
}

func TestBuscarEjerciciosPorCriterio(t *testing.T) {
	t.Parallel()

	casos := []struct {
		nombre      string
		codigo      string
		esperado    []string
		errEsperado string
	}{
		{nombre: "devuelve ejercicios ordenados del criterio", codigo: "1.1", esperado: []string{"Ejercicio A", "Ejercicio B"}, errEsperado: ""},
		{nombre: "falla con codigo vacio", codigo: "   ", esperado: nil, errEsperado: "vacío"},
		{nombre: "falla si el criterio no existe", codigo: "9.9", esperado: nil, errEsperado: "no existe"},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			t.Parallel()
			cat := catalogoBase(t)
			for _, ej := range []struct {
				enunciado string
				criterio  string
			}{
				{"Ejercicio B", "1.1"},
				{"Ejercicio A", "1.1"},
				{"Ejercicio C", "2.1"},
			} {
				if err := cat.CatalogarEjercicio(ej.enunciado, []string{ej.criterio}, []string{"2.A.2.3."}); err != nil {
					t.Fatalf("error inesperado al precargar %q: %v", ej.enunciado, err)
				}
			}

			obtenido, err := cat.BuscarEjerciciosPorCriterio(tc.codigo)
			comprobarError(t, err, tc.errEsperado)
			if !slices.Equal(obtenido, tc.esperado) {
				t.Fatalf("obtenido = %v, esperado = %v", obtenido, tc.esperado)
			}
		})
	}
}
