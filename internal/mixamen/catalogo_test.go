package mixamen

import (
	"errors"
	"slices"
	"testing"
)

func probarRegistroCurricular(
	t *testing.T,
	registrar func(*Catalogo, string, string) error,
	codigoValido, descValida string,
	errDuplicado error,
) {
	t.Helper()

	casos := []struct {
		nombre      string
		precargar   bool
		codigo      string
		descripcion string
		errEsperado error
	}{
		{
			nombre:      "registra elemento valido",
			codigo:      codigoValido,
			descripcion: descValida,
			errEsperado: nil,
		},
		{
			nombre:      "falla con codigo vacio",
			codigo:      "",
			descripcion: "Descripción válida",
			errEsperado: ErrCodigoVacio,
		},
		{
			nombre:      "falla con descripcion vacia",
			codigo:      codigoValido,
			descripcion: "   ",
			errEsperado: ErrDescripcionVacia,
		},
		{
			nombre:      "falla con elemento duplicado",
			precargar:   true,
			codigo:      codigoValido,
			descripcion: "Otra descripción",
			errEsperado: errDuplicado,
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			cat := NuevoCatalogo()
			if tc.precargar {
				if err := registrar(cat, codigoValido, descValida); err != nil {
					t.Fatalf("error inesperado al precargar: %v", err)
				}
			}

			err := registrar(cat, tc.codigo, tc.descripcion)
			if !errors.Is(err, tc.errEsperado) {
				t.Fatalf("se esperaba %v, se obtuvo: %v", tc.errEsperado, err)
			}
		})
	}
}

func TestRegistrarCriterio(t *testing.T) {
	probarRegistroCurricular(
		t,
		(*Catalogo).RegistrarCriterio,
		"1.1",
		"Interpretar problemas matemáticos de la vida cotidiana",
		ErrCriterioDuplicado,
	)
}

func TestRegistrarSaber(t *testing.T) {
	probarRegistroCurricular(
		t,
		(*Catalogo).RegistrarSaber,
		"2.A.2.3.",
		"Números enteros, fraccionarios, decimales y raíces",
		ErrSaberDuplicado,
	)
}

func TestCatalogarEjercicio(t *testing.T) {
	casos := []struct {
		nombre      string
		precargar   bool
		enunciado   string
		criterios   []string
		saberes     []string
		errEsperado error
	}{
		{
			nombre:      "cataloga ejercicio correctamente",
			enunciado:   "Calcula 3/4 de 120 euros.",
			criterios:   []string{"1.1"},
			saberes:     []string{"2.A.2.3."},
			errEsperado: nil,
		},
		{
			nombre:      "falla con enunciado vacio",
			enunciado:   "   ",
			criterios:   []string{"1.1"},
			saberes:     []string{"2.A.2.3."},
			errEsperado: ErrEnunciadoVacio,
		},
		{
			nombre:      "falla con ejercicio duplicado",
			precargar:   true,
			enunciado:   "Calcula 3/4 de 120 euros.",
			criterios:   []string{"1.1"},
			saberes:     []string{"2.A.2.3."},
			errEsperado: ErrEjercicioDuplicado,
		},
		{
			nombre:      "falla si falta criterio",
			enunciado:   "Ejercicio sin criterios",
			criterios:   nil,
			saberes:     []string{"2.A.2.3."},
			errEsperado: ErrSinJustificacionCurricular,
		},
		{
			nombre:      "falla si falta saber basico",
			enunciado:   "Ejercicio sin saberes",
			criterios:   []string{"1.1"},
			saberes:     nil,
			errEsperado: ErrSinJustificacionCurricular,
		},
		{
			nombre:      "falla si el criterio no existe en el catalogo",
			enunciado:   "Otro ejercicio",
			criterios:   []string{"9.9"},
			saberes:     []string{"2.A.2.3."},
			errEsperado: ErrCriterioNoEncontrado,
		},
		{
			nombre:      "falla si el saber no existe en el catalogo",
			enunciado:   "Otro ejercicio",
			criterios:   []string{"1.1"},
			saberes:     []string{"9.Z.9."},
			errEsperado: ErrSaberNoEncontrado,
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			cat := NuevoCatalogo()
			_ = cat.RegistrarCriterio("1.1", "Interpretar problemas matemáticos")
			_ = cat.RegistrarSaber("2.A.2.3.", "Números enteros y fraccionarios")

			if tc.precargar {
				_ = cat.CatalogarEjercicio("Calcula 3/4 de 120 euros.", []string{"1.1"}, []string{"2.A.2.3."})
			}

			err := cat.CatalogarEjercicio(tc.enunciado, tc.criterios, tc.saberes)
			if !errors.Is(err, tc.errEsperado) {
				t.Fatalf("se esperaba %v, se obtuvo: %v", tc.errEsperado, err)
			}
		})
	}
}

func TestBuscarEjerciciosPorCriterio(t *testing.T) {
	casos := []struct {
		nombre      string
		codigo      string
		want        []string
		errEsperado error
	}{
		{
			nombre:      "devuelve ejercicios ordenados del criterio",
			codigo:      "1.1",
			want:        []string{"Ejercicio A", "Ejercicio B"},
			errEsperado: nil,
		},
		{
			nombre:      "falla con codigo vacio",
			codigo:      "   ",
			want:        nil,
			errEsperado: ErrCodigoVacio,
		},
		{
			nombre:      "falla si el criterio no existe",
			codigo:      "9.9",
			want:        nil,
			errEsperado: ErrCriterioNoEncontrado,
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			cat := NuevoCatalogo()
			_ = cat.RegistrarCriterio("1.1", "Interpretar problemas")
			_ = cat.RegistrarCriterio("2.1", "Comprobar soluciones")
			_ = cat.RegistrarSaber("2.A.2.3.", "Números racionales")
			_ = cat.CatalogarEjercicio("Ejercicio B", []string{"1.1"}, []string{"2.A.2.3."})
			_ = cat.CatalogarEjercicio("Ejercicio A", []string{"1.1"}, []string{"2.A.2.3."})
			_ = cat.CatalogarEjercicio("Ejercicio C", []string{"2.1"}, []string{"2.A.2.3."})

			got, err := cat.BuscarEjerciciosPorCriterio(tc.codigo)
			if !errors.Is(err, tc.errEsperado) {
				t.Fatalf("se esperaba %v, se obtuvo: %v", tc.errEsperado, err)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("se esperaba %v, se obtuvo %v", tc.want, got)
			}
		})
	}
}
