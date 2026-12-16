package mixamen

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const rutaCurriculoTest = "testdata/curriculo_1_3_eso.html"

func catalogoOficial(t *testing.T) Catalogo {
	t.Helper()

	cat, err := NewCatalogo(rutaCurriculoTest)
	if err != nil {
		t.Fatalf("error inesperado al cargar el currículo oficial: %v", err)
	}
	return cat
}

func TestNewCatalogo(t *testing.T) {
	t.Parallel()

	t.Run("carga criterios y saberes desde el HTML oficial", func(t *testing.T) {
		t.Parallel()
		cat := catalogoOficial(t)

		if _, err := cat.Criterio("1.1"); err != nil {
			t.Fatalf("no se cargó el criterio 1.1: %v", err)
		}
		if _, err := cat.Criterio("10.2"); err != nil {
			t.Fatalf("no se cargó el criterio 10.2: %v", err)
		}
		if _, err := cat.Saber("A.2.3"); err != nil {
			t.Fatalf("no se cargó el saber A.2.3: %v", err)
		}
		if _, err := cat.Saber("F.3.2"); err != nil {
			t.Fatalf("no se cargó el saber F.3.2: %v", err)
		}
	})

	t.Run("falla si el fichero no existe", func(t *testing.T) {
		t.Parallel()
		if _, err := NewCatalogo("testdata/no_existe.html"); err == nil {
			t.Fatal("se esperaba error al abrir un fichero inexistente")
		}
	})

	t.Run("falla si el HTML no tiene la estructura esperada", func(t *testing.T) {
		t.Parallel()
		rutaInvalida := filepath.Join(t.TempDir(), "invalido.html")
		if err := os.WriteFile(rutaInvalida, []byte("<html><body>Vacío</body></html>"), 0o600); err != nil {
			t.Fatalf("no se pudo crear el fichero temporal: %v", err)
		}

		if _, err := NewCatalogo(rutaInvalida); err == nil {
			t.Fatal("se esperaba error con un HTML sin sección de saberes básicos")
		}
	})
}

func TestObjetosValorCurriculares(t *testing.T) {
	t.Parallel()

	cat := catalogoOficial(t)

	t.Run("extrae CriterioEvaluacion y calcula su afinidad", func(t *testing.T) {
		t.Parallel()
		crit, err := cat.Criterio("1.1")
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if crit.Codigo() != "1.1" {
			t.Fatalf("código = %q, esperado \"1.1\"", crit.Codigo())
		}
		if !strings.Contains(crit.Descripcion(), "Interpretar problemas") {
			t.Fatalf("descripción inesperada: %q", crit.Descripcion())
		}
		if crit.Afinidad([]string{"problema", "dato"}) < 2 {
			t.Fatalf("se esperaba afinidad >= 2, obtenida %d", crit.Afinidad([]string{"problema", "dato"}))
		}
		if crit.Afinidad([]string{"hipotenusa"}) != 0 {
			t.Fatalf("se esperaba afinidad 0 para concepto ajeno, obtenida %d", crit.Afinidad([]string{"hipotenusa"}))
		}
	})

	t.Run("extrae SaberBasico y calcula su afinidad", func(t *testing.T) {
		t.Parallel()
		saber, err := cat.Saber("A.2.3")
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if saber.Codigo() != "A.2.3" {
			t.Fatalf("código = %q, esperado \"A.2.3\"", saber.Codigo())
		}
		if saber.Bloque() != "Sentido numérico" {
			t.Fatalf("bloque = %q, esperado \"Sentido numérico\"", saber.Bloque())
		}
		if saber.Afinidad([]string{"fraccionario", "decimal", "raiz"}) < 3 {
			t.Fatalf("se esperaba afinidad >= 3, obtenida %d", saber.Afinidad([]string{"fraccionario", "decimal", "raiz"}))
		}
	})

	t.Run("falla al pedir codigos inexistentes o vacios", func(t *testing.T) {
		t.Parallel()
		if _, err := cat.Criterio("99.9"); err == nil {
			t.Fatal("se esperaba error para criterio inexistente")
		}
		if _, err := cat.Criterio("   "); err == nil {
			t.Fatal("se esperaba error para código de criterio vacío")
		}
		if _, err := cat.Saber("Z.9.9"); err == nil {
			t.Fatal("se esperaba error para saber inexistente")
		}
		if _, err := cat.Saber(""); err == nil {
			t.Fatal("se esperaba error para código de saber vacío")
		}
	})
}

func TestCatalogarEjercicio(t *testing.T) {
	t.Parallel()

	casos := []struct {
		nombre           string
		enunciado        string
		conceptoEsperado string
		saberPrincipal   string
		criterioEsperado string
		errEsperado      string
	}{
		{
			nombre:           "vincula ejercicio de relacion pitagorica en figuras planas",
			enunciado:        "Aplica conocimientos previos sobre la relación pitagórica en figuras planas para calcular la hipotenusa de un triángulo rectángulo.",
			conceptoEsperado: "pitagorica",
			saberPrincipal:   "C.1.2",
			criterioEsperado: "5.1",
		},
		{
			nombre:           "vincula ejercicio de ecuaciones y sistemas lineales",
			enunciado:        "Resuelve ecuaciones y sistemas lineales buscando soluciones en situaciones cotidianas.",
			conceptoEsperado: "ecuacion",
			saberPrincipal:   "D.4.3",
			criterioEsperado: "1.3",
		},
		{
			nombre:           "vincula ejercicio de porcentajes y rebajas de precios",
			enunciado:        "Interpreta los datos del problema para calcular porcentajes y aumentos porcentuales en rebajas de precios.",
			conceptoEsperado: "porcentaje",
			saberPrincipal:   "A.5.3",
			criterioEsperado: "1.1",
		},
		{
			nombre:      "falla con enunciado vacio",
			enunciado:   "   ",
			errEsperado: "vacío",
		},
		{
			nombre:      "falla si no hay conceptos matematicos aislables",
			enunciado:   "El de la",
			errEsperado: "conceptos",
		},
		{
			nombre:      "falla si ningun criterio o saber coincide",
			enunciado:   "Hola qué tal",
			errEsperado: "relacionados",
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			t.Parallel()
			cat := catalogoOficial(t)

			ej, err := cat.CatalogarEjercicio(tc.enunciado)
			if tc.errEsperado != "" {
				if err == nil || !strings.Contains(err.Error(), tc.errEsperado) {
					t.Fatalf("error = %v, se esperaba que contuviera %q", err, tc.errEsperado)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}

			if !slices.Contains(ej.Conceptos(), tc.conceptoEsperado) {
				t.Fatalf("conceptos = %v, falta %q", ej.Conceptos(), tc.conceptoEsperado)
			}
			if len(ej.Saberes()) == 0 || ej.Saberes()[0].Codigo() != tc.saberPrincipal {
				t.Fatalf("saberes = %v, se esperaba %q como principal", ej.Saberes(), tc.saberPrincipal)
			}

			var codigosCriterios []string
			for _, c := range ej.Criterios() {
				codigosCriterios = append(codigosCriterios, c.Codigo())
			}
			if !slices.Contains(codigosCriterios, tc.criterioEsperado) {
				t.Fatalf("criterios vinculados = %v, falta %q", codigosCriterios, tc.criterioEsperado)
			}
		})
	}

	t.Run("rechaza ejercicios duplicados y protege sus slices internos", func(t *testing.T) {
		t.Parallel()
		cat := catalogoOficial(t)
		enunciado := "Interpreta los datos del problema para calcular porcentajes y aumentos porcentuales en rebajas de precios."

		ej, err := cat.CatalogarEjercicio(enunciado)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if _, err := cat.CatalogarEjercicio(enunciado); err == nil {
			t.Fatal("se esperaba error al catalogar un ejercicio duplicado")
		}

		conceptos := ej.Conceptos()
		conceptos[0] = "alterado"
		if ej.Conceptos()[0] == "alterado" {
			t.Fatal("el slice interno de conceptos no debería mutar al modificar la copia")
		}
	})
}
